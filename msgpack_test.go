package ivms

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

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
// MsgPack as it is in JSON.
func TestMsgPackTags(t *testing.T) {
	structs := payloadStructs()
	require.Contains(t, structs, "DateAndPlaceOfBirth", "nested types should be found")

	for name, typ := range structs {
		t.Run(name, func(t *testing.T) {
			for field := range typ.Fields() {
				tag, ok := field.Tag.Lookup("msgpack")
				require.True(t, ok, "%s should have a msgpack tag", field.Name)
				require.Equal(t, field.Tag.Get("json"), tag, "the msgpack tag of %s should match its json tag", field.Name)
			}
		})
	}
}
