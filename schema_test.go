package ivms

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/stretchr/testify/require"
)

// schemaBase is the prefix of the identifiers of the definitions in the bundled
// IVMS 101.2023 schema.
const schemaBase = "https://www.intervasp.org/schemas/101.2023/"

// readBundle returns a fresh copy of the bundled IVMS 101.2023 schema.
func readBundle(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", "ivms101.bundle.json"))
	require.NoError(t, err, "the schema bundle should be readable")
	return data
}

// validateSchema checks the JSON encoding of v against one definition in the
// schema, named by its identifier and an optional JSON pointer, such as
// "address" or "naturalPerson#/properties/dateAndPlaceOfBirth". A definition
// without an identifier is named by its pointer, such as
// "#/$defs/IntermediaryVASP", a property of the payload is named as
// "#/properties/originator", and "#/" is the whole payload.
func validateSchema(t *testing.T, definition string, v any) error {
	t.Helper()

	var bundle jsonschema.Schema
	require.NoError(t, json.Unmarshal(readBundle(t), &bundle), "the schema bundle should parse")

	// A definition cannot be loaded by its identifier alone, so wrap a reference
	// to it in a schema that carries all of the definitions.
	ref := schemaBase + definition
	if strings.HasPrefix(definition, "#/$defs/") {
		ref = definition
	}
	wrapper := &jsonschema.Schema{Schema: bundle.Schema, Ref: ref, Defs: bundle.Defs}
	if definition == "#/" {
		wrapper = &bundle
	}
	if name, ok := strings.CutPrefix(definition, "#/properties/"); ok {
		wrapper = bundle.Properties[name]
		require.NotNil(t, wrapper, "the payload should have the %s property", name)
		wrapper.Schema, wrapper.Defs = bundle.Schema, bundle.Defs
	}
	resolved, err := wrapper.Resolve(nil)
	require.NoError(t, err, "the %s definition should resolve", definition)

	data, err := json.Marshal(v)
	require.NoError(t, err, "the value should marshal")

	var instance any
	require.NoError(t, json.Unmarshal(data, &instance), "the encoded value should parse")
	return resolved.Validate(instance)
}

// schemaFields returns the property names and the required property names of a
// definition, named as for [validateSchema]. A definition starting with "#/" is
// a pointer from the root of the schema instead.
func schemaFields(t *testing.T, definition string) (properties, required []string) {
	t.Helper()

	var bundle map[string]any
	require.NoError(t, json.Unmarshal(readBundle(t), &bundle), "the schema bundle should parse")

	id, pointer, _ := strings.Cut(definition, "#/")
	node := any(bundle)
	if id != "" {
		defs, ok := bundle["$defs"].(map[string]any)
		require.True(t, ok, "the schema bundle should have definitions")
		node = defs[schemaBase+id]
	}
	if pointer != "" {
		for part := range strings.SplitSeq(pointer, "/") {
			object, ok := node.(map[string]any)
			require.True(t, ok, "the pointer in %s should name an object", definition)
			node = object[part]
		}
	}

	object, ok := node.(map[string]any)
	require.True(t, ok, "the schema should have the %s definition", definition)

	fields, ok := object["properties"].(map[string]any)
	require.True(t, ok, "the %s definition should have properties", definition)

	// Some definitions require nothing.
	names, _ := object["required"].([]any)
	for _, name := range names {
		required = append(required, name.(string))
	}

	return slices.Collect(maps.Keys(fields)), required
}

// jsonKeys returns the names of the members in the JSON encoding of v.
func jsonKeys(t *testing.T, v any) []string {
	t.Helper()

	data, err := json.Marshal(v)
	require.NoError(t, err, "the value should marshal")

	var object map[string]any
	require.NoError(t, json.Unmarshal(data, &object), "the value should encode as an object")
	return slices.Collect(maps.Keys(object))
}

// testSchemaFields checks the JSON field names of a type against a definition.
// The full value must have every field set. The schema allows unknown
// properties, so validation alone would not catch a misspelled name.
func testSchemaFields[T any](t *testing.T, definition string, full T) {
	t.Helper()
	properties, required := schemaFields(t, definition)

	t.Run("field names", func(t *testing.T) {
		require.ElementsMatch(t, properties, jsonKeys(t, full), "a full value should encode exactly the schema properties")
	})

	t.Run("omitted fields", func(t *testing.T) {
		var empty T
		require.ElementsMatch(t, required, jsonKeys(t, empty), "an empty value should encode only the required properties")
	})

	t.Run("round trip", func(t *testing.T) {
		data, err := json.Marshal(full)
		require.NoError(t, err, "the full value should marshal")

		var decoded T
		require.NoError(t, json.Unmarshal(data, &decoded), "the full value should decode")
		require.Equal(t, full, decoded, "decoding should restore the value")
	})
}
