package ivms

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tinylib/msgp/msgp"
)

// msgpackValue is a pointer to a type with all of the generated methods.
type msgpackValue[T any] interface {
	*T
	msgp.Marshaler
	msgp.Unmarshaler
	msgp.Encodable
	msgp.Decodable
}

// requireSameAsJSON checks that the MsgPack message has the same members and
// values as the JSON encoding of v.
func requireSameAsJSON(t *testing.T, v any, message []byte) {
	t.Helper()

	expected, err := json.Marshal(v)
	require.NoError(t, err, "the value should marshal as JSON")

	var actual bytes.Buffer
	_, err = msgp.UnmarshalAsJSON(&actual, message)
	require.NoError(t, err, "the message should convert to JSON")
	require.JSONEq(t, string(expected), actual.String(), "MsgPack should mirror JSON")
}

// payloadStructs returns every struct type that makes up a payload, keyed by
// name. A [Date] is left out, since it is encoded as a single value.
func payloadStructs() map[string]reflect.Type {
	found := make(map[string]reflect.Type)

	var walk func(reflect.Type)
	walk = func(t reflect.Type) {
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice:
			walk(t.Elem())
		case reflect.Struct:
			if t == reflect.TypeFor[Date]() || found[t.Name()] != nil {
				return
			}
			found[t.Name()] = t
			for field := range t.Fields() {
				walk(field.Type)
			}
		}
	}

	walk(reflect.TypeFor[IdentityPayload]())
	return found
}

// TestMsgPackTags checks that every field of a payload is named and omitted in
// MsgPack as it is in JSON. A list that is always written must also have the
// allownil option, so that a nil one is written as nil rather than as empty.
func TestMsgPackTags(t *testing.T) {
	structs := payloadStructs()
	require.Contains(t, structs, "DateAndPlaceOfBirth", "nested types should be found")

	for name, typ := range structs {
		t.Run(name, func(t *testing.T) {
			for field := range typ.Fields() {
				tag, ok := field.Tag.Lookup("msgpack")
				require.True(t, ok, "%s should have a msgpack tag", field.Name)

				expected := field.Tag.Get("json")
				if field.Type.Kind() == reflect.Slice && !strings.HasSuffix(expected, ",omitempty") {
					expected += ",allownil"
				}
				require.Equal(t, expected, tag, "the msgpack tag of %s should match its json tag", field.Name)
			}
		})
	}
}

func TestMsgPack(t *testing.T) {
	full := fullIdentityPayload()
	minimal := IdentityPayload{
		Originator:      Originator{OriginatorPersons: []Person{{NaturalPerson: &NaturalPerson{}}}},
		Beneficiary:     Beneficiary{BeneficiaryPersons: []Person{{LegalPerson: &LegalPerson{}}}},
		PayloadMetadata: PayloadMetadata{PayloadVersion: PayloadVersion101_2023},
	}

	t.Run("marshal", func(t *testing.T) {
		message, err := full.MarshalMsg(nil)

		require.NoError(t, err, "a full payload should marshal")
		requireSameAsJSON(t, full, message)
	})

	t.Run("encode", func(t *testing.T) {
		var message bytes.Buffer

		require.NoError(t, msgp.Encode(&message, &full), "a full payload should encode")
		requireSameAsJSON(t, full, message.Bytes())
	})

	t.Run("omitted fields", func(t *testing.T) {
		// Required fields that are empty are still written, as they are in JSON.
		message, err := minimal.MarshalMsg(nil)

		require.NoError(t, err, "a minimal payload should marshal")
		requireSameAsJSON(t, minimal, message)
	})

	t.Run("empty lists", func(t *testing.T) {
		// A nil list and an empty one stay distinct, as they do in JSON.
		empty := IdentityPayload{
			Originator:  Originator{OriginatorPersons: []Person{}},
			Beneficiary: Beneficiary{},
		}

		message, err := empty.MarshalMsg(nil)

		require.NoError(t, err, "the payload should marshal")
		requireSameAsJSON(t, empty, message)
	})

	t.Run("unmarshal", func(t *testing.T) {
		message, err := full.MarshalMsg(nil)
		require.NoError(t, err, "a full payload should marshal")

		var decoded IdentityPayload
		rest, err := decoded.UnmarshalMsg(message)

		require.NoError(t, err, "the message should unmarshal")
		require.Empty(t, rest, "the whole message should be read")
		require.Equal(t, full, decoded, "unmarshaling should restore the payload")
	})

	t.Run("decode", func(t *testing.T) {
		var message bytes.Buffer
		require.NoError(t, msgp.Encode(&message, &full), "a full payload should encode")

		var decoded IdentityPayload

		require.NoError(t, msgp.Decode(&message, &decoded), "the message should decode")
		require.Equal(t, full, decoded, "decoding should restore the payload")
	})
}

// testMsgPackRejects checks that both ways of decoding a map with one string
// member return the expected error.
func testMsgPackRejects[T any, P msgpackValue[T]](t *testing.T, key, value string, expected error) {
	t.Helper()
	message := msgp.AppendString(msgp.AppendString(msgp.AppendMapHeader(nil, 1), key), value)

	_, err := P(new(T)).UnmarshalMsg(message)
	require.ErrorIs(t, err, expected, "unmarshaling %s of %q should fail", key, value)

	err = msgp.Decode(bytes.NewReader(message), P(new(T)))
	require.ErrorIs(t, err, expected, "decoding %s of %q should fail", key, value)
}

func TestMsgPackRejectsValues(t *testing.T) {
	t.Run("natural person name type", func(t *testing.T) {
		testMsgPackRejects[NaturalPersonNameID](t, "nameIdentifierType", "legl", ErrUnknownCode)
	})

	t.Run("legal person name type", func(t *testing.T) {
		testMsgPackRejects[LegalPersonNameID](t, "legalPersonNameIdentifierType", "NOPE", ErrUnknownCode)
	})

	t.Run("address type", func(t *testing.T) {
		testMsgPackRejects[Address](t, "addressType", "", ErrUnknownCode)
	})

	t.Run("national identifier type", func(t *testing.T) {
		testMsgPackRejects[NationalIdentification](t, "nationalIdentifierType", "NOPE", ErrUnknownCode)
	})

	t.Run("transliteration method", func(t *testing.T) {
		testMsgPackRejects[PayloadMetadata](t, "transliterationMethod", "NOPE", ErrUnknownCode)
	})

	t.Run("payload version", func(t *testing.T) {
		testMsgPackRejects[PayloadMetadata](t, "payloadVersion", "102", ErrUnknownCode)
	})

	t.Run("date", func(t *testing.T) {
		testMsgPackRejects[DateAndPlaceOfBirth](t, "dateOfBirth", "1990-02-30", ErrInvalidDate)
	})

	t.Run("date out of range", func(t *testing.T) {
		birth := DateAndPlaceOfBirth{DateOfBirth: NewDate(10000, 1, 1)}

		_, err := birth.MarshalMsg(nil)
		require.ErrorIs(t, err, ErrInvalidDate, "marshaling a five digit year should fail")

		err = msgp.Encode(&bytes.Buffer{}, &birth)
		require.ErrorIs(t, err, ErrInvalidDate, "encoding a five digit year should fail")
	})
}

func TestMsgPackFieldNames(t *testing.T) {
	// A map with a required field, a field under the wrong case, and a field
	// that no type has.
	message := msgp.AppendMapHeader(nil, 3)
	message = msgp.AppendString(msgp.AppendString(message, "country"), "US")
	message = msgp.AppendString(msgp.AppendString(message, "TownName"), "Walnut")
	message = msgp.AppendString(msgp.AppendString(message, "extra"), "ignored")

	var address Address
	_, err := address.UnmarshalMsg(message)

	require.NoError(t, err, "unknown fields should be skipped")
	require.Equal(t, Address{Country: "US"}, address, "field names should match exactly")
}
