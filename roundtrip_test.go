package ivms

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tinylib/msgp/msgp"
	"go.trisa.dev/ivms/pb"
	"google.golang.org/protobuf/proto"
)

// roundTripper is a pointer to a type that has every format, where M is its
// protocol buffer message.
type roundTripper[T any, M proto.Message] interface {
	*T
	msgp.Marshaler
	msgp.Unmarshaler
	msgp.Encodable
	msgp.Decodable
	Proto() (M, error)
	FromProto(M) error
}

// msgpackAPIs are the two ways that the generated code writes and reads MsgPack.
var msgpackAPIs = []struct {
	name      string
	roundTrip func(t *testing.T, from msgp.Marshaler, stream msgp.Encodable, to msgp.Unmarshaler, streamTo msgp.Decodable)
}{
	{"Marshal", func(t *testing.T, from msgp.Marshaler, _ msgp.Encodable, to msgp.Unmarshaler, _ msgp.Decodable) {
		data, err := from.MarshalMsg(nil)
		require.NoError(t, err, "the value should marshal as MsgPack")

		rest, err := to.UnmarshalMsg(data)
		require.NoError(t, err, "the MsgPack should unmarshal")
		require.Empty(t, rest, "unmarshaling should read the whole value")
	}},
	{"Encode", func(t *testing.T, _ msgp.Marshaler, from msgp.Encodable, _ msgp.Unmarshaler, to msgp.Decodable) {
		var buffer bytes.Buffer
		require.NoError(t, msgp.Encode(&buffer, from), "the value should encode as MsgPack")
		require.NoError(t, msgp.Decode(&buffer, to), "the MsgPack should decode")
	}},
}

// roundTrip sends a value from JSON through MsgPack, then protocol buffers, and
// back to JSON, once with each MsgPack API. Every step must give the value that
// load read, and the JSON at the end must match want. If want is nil, it must
// match the encoding of the loaded value instead, for input in an old layout.
func roundTrip[T any, M proto.Message, P roundTripper[T, M]](t *testing.T, data []byte, load func([]byte, P) error, want []byte) {
	t.Helper()

	loaded := P(new(T))
	require.NoError(t, load(data, loaded), "the JSON should load")

	if want == nil {
		var err error
		want, err = json.Marshal(loaded)
		require.NoError(t, err, "the loaded value should encode as JSON")
	}

	for _, api := range msgpackAPIs {
		t.Run(api.name, func(t *testing.T) {
			unpacked := P(new(T))
			api.roundTrip(t, loaded, loaded, unpacked, unpacked)
			require.Equal(t, loaded, unpacked, "MsgPack should preserve the value")

			msg, err := unpacked.Proto()
			require.NoError(t, err, "the value should convert to protobuf")
			wire, err := proto.Marshal(msg)
			require.NoError(t, err, "the message should marshal")
			decoded := msg.ProtoReflect().New().Interface().(M)
			require.NoError(t, proto.Unmarshal(wire, decoded), "the message should unmarshal")

			converted := P(new(T))
			require.NoError(t, converted.FromProto(decoded), "the message should convert back")
			require.Equal(t, loaded, converted, "protobuf should preserve the value")

			encoded, err := json.Marshal(converted)
			require.NoError(t, err, "the result should encode as JSON")
			require.JSONEq(t, string(want), string(encoded), "the JSON should not change")
		})
	}
}

// loadJSON loads JSON in the form of the schema.
func loadJSON[T any](data []byte, value *T) error {
	return json.Unmarshal(data, value)
}

// loadTrisa loads JSON written by TRISA's types.
func loadTrisa[T legacyValue](data []byte, value *T) error {
	return UnmarshalLegacyJSON(data, value)
}

// TestRoundTrip checks that every valid fixture arrives unchanged after passing
// through all of the formats.
func TestRoundTrip(t *testing.T) {
	payload := func(input, want []byte, load func([]byte, *IdentityPayload) error) func(*testing.T) {
		return func(t *testing.T) {
			roundTrip[IdentityPayload, *pb.IdentityPayload](t, input, load, want)
		}
	}

	// Messages in the form of the schema must come back as they were.
	for _, dir := range []string{"examples", "valid"} {
		for _, name := range fixtureNames(t, dir) {
			if name == notSchemaValid {
				continue
			}
			data := readFixture(t, dir, name)
			t.Run(dir+"/"+name, payload(data, data, loadJSON[IdentityPayload]))
		}
	}

	// The fixtures have no phonetic names, so a payload with every field set is
	// added.
	full, err := json.Marshal(fullIdentityPayload())
	require.NoError(t, err, "the full payload should marshal")
	t.Run("every field", payload(full, full, loadJSON[IdentityPayload]))

	// TRISA's JSON has another layout, so what is loaded must be preserved.
	for _, name := range []string{"identity_payload.json", "identity_payload_alt.json", "identity_payload.pb.json"} {
		t.Run("trisa/"+name, payload(readFixture(t, "trisa", name), nil, loadTrisa[IdentityPayload]))
	}

	t.Run("trisa/address.json", func(t *testing.T) {
		roundTrip[Address, *pb.Address](t, readFixture(t, "trisa", "address.json"), loadTrisa[Address], nil)
	})
	t.Run("trisa/natural_person.json", func(t *testing.T) {
		roundTrip[NaturalPerson, *pb.NaturalPerson](t, readFixture(t, "trisa", "natural_person.json"), loadTrisa[NaturalPerson], nil)
	})
	t.Run("trisa/legal_person.json", func(t *testing.T) {
		roundTrip[LegalPerson, *pb.LegalPerson](t, readFixture(t, "trisa", "legal_person.json"), loadTrisa[LegalPerson], nil)
	})
	for _, name := range []string{"person_natural_person.json", "person_legal_person.json"} {
		t.Run("trisa/"+name, func(t *testing.T) {
			roundTrip[Person, *pb.Person](t, readFixture(t, "trisa", name), loadTrisa[Person], nil)
		})
	}
	t.Run("trisa/national_identification.json", func(t *testing.T) {
		data := readFixture(t, "trisa", "national_identification.json")
		roundTrip[NationalIdentification, *pb.NationalIdentification](t, data, loadJSON[NationalIdentification], data)
	})
}
