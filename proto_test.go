package ivms

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// converter is the pointer to a native type, with its conversion methods.
type converter[N any, M proto.Message] interface {
	*N
	Proto() (M, error)
	FromProto(M) error
}

// testConversion checks that a value with every field set and its message
// convert into each other, and that nil and empty values convert safely.
func testConversion[N any, M proto.Message, P converter[N, M]](t *testing.T, native N, msg M) {
	t.Helper()

	t.Run("to protobuf", func(t *testing.T) {
		got, err := P(&native).Proto()
		require.NoError(t, err, "the value should convert")
		require.True(t, proto.Equal(msg, got), "expected %v, got %v", msg, got)
		requireAllFieldsSet(t, got.ProtoReflect())
	})

	t.Run("from protobuf", func(t *testing.T) {
		var got N
		require.NoError(t, P(&got).FromProto(msg), "the message should convert")
		require.Equal(t, native, got, "every field should be converted")
	})

	t.Run("nil message", func(t *testing.T) {
		var zero N
		var nilMsg M
		got := native
		require.NoError(t, P(&got).FromProto(nilMsg), "a nil message should convert")
		require.Equal(t, zero, got, "a nil message should give the zero value")
	})
}

// requireAllFieldsSet checks that every field of a message has a value, so that
// no field is left out of a conversion test. Nested messages are checked by the
// tests of their own types. It passes over enums, where zero may be a code, the
// unused side of a oneof, and fields that are not written: deprecated ones and
// the account numbers of a party, which go on its persons.
func requireAllFieldsSet(t *testing.T, msg protoreflect.Message) {
	t.Helper()

	fields := msg.Descriptor().Fields()
	for i := range fields.Len() {
		field := fields.Get(i)
		options, _ := field.Options().(*descriptorpb.FieldOptions)
		unused := field.ContainingOneof() != nil && !msg.Has(field)
		partyAccounts := field.FullName() == "ivms101.Originator.account_numbers" ||
			field.FullName() == "ivms101.Beneficiary.account_numbers"
		if field.Kind() == protoreflect.EnumKind || unused || options.GetDeprecated() || partyAccounts {
			continue
		}
		require.True(t, msg.Has(field), "%s should be set", field.FullName())
	}
}

// must returns a converted message, for building the expected message of a type
// from parts that have tests of their own.
func must[M any](msg M, err error) M {
	if err != nil {
		panic(err)
	}
	return msg
}
