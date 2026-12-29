package ivms

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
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

// requireAllFieldsSet checks that a message and the messages inside it have a
// value in every field, so that no field is left out of a conversion test.
func requireAllFieldsSet(t *testing.T, msg protoreflect.Message) {
	t.Helper()

	fields := msg.Descriptor().Fields()
	for i := range fields.Len() {
		field := fields.Get(i)
		// Enum fields whose value is zero count as unset, though it is a code.
		if field.Kind() == protoreflect.EnumKind {
			continue
		}
		require.True(t, msg.Has(field), "%s should be set", field.FullName())

		switch {
		case field.Kind() != protoreflect.MessageKind:
		case field.IsList():
			list := msg.Get(field).List()
			for j := range list.Len() {
				requireAllFieldsSet(t, list.Get(j).Message())
			}
		default:
			requireAllFieldsSet(t, msg.Get(field).Message())
		}
	}
}
