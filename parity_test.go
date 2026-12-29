package ivms

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
	"google.golang.org/protobuf/encoding/protojson"
)

// TestValidateSchemaParity changes the fixtures one value at a time and checks
// that [IdentityPayload.Validate] and the JSON schema agree on which of the
// results are valid, apart from the [commentRules].
//
// The two are compared on the message as these types encode it, which is where
// they can differ from the message as it was sent: decoding cannot tell an empty
// optional value from a missing one.
//
// It checks thousands of messages against the schema, so it is skipped in short
// mode.
func TestValidateSchemaParity(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the schema parity test in short mode")
	}

	schema := payloadSchema(t)

	// The rules that changes to the fixtures were seen to break.
	broken := make(map[Rule]bool)
	valid, invalid := 0, 0

	// check compares the two validators on one message.
	check := func(t *testing.T, description string, message any) {
		t.Helper()

		data, err := json.Marshal(message)
		require.NoError(t, err, "%s: the message should marshal", description)

		// Decoding rejects some messages outright, which the schema must also do.
		var payload IdentityPayload
		if err := json.Unmarshal(data, &payload); err != nil {
			require.Error(t, schema.Validate(message), "%s: the schema should reject what cannot be decoded: %v", description, err)
			invalid++
			return
		}

		validateErr := payload.Validate()
		if errs, ok := errors.AsType[ValidationErrors](validateErr); ok {
			for _, e := range errs {
				broken[e.Rule] = true
			}
		}

		// A VASP without its person decodes but cannot be encoded again, so the
		// message is compared as it was sent.
		instance := message
		if encoded, err := json.Marshal(payload); err == nil {
			require.NoError(t, json.Unmarshal(encoded, &instance), "%s: the encoded payload should parse", description)
		} else {
			require.Error(t, validateErr, "%s: a payload that cannot be encoded should be invalid", description)
		}

		schemaErr := schema.Validate(instance)
		require.Equal(t, schemaErr == nil, !brokeKeywords(validateErr),
			"%s: the validators should agree\nschema: %v\nValidate: %v", description, schemaErr, validateErr)

		if validateErr == nil {
			valid++
		} else {
			invalid++
		}
	}

	for name, fixture := range parityFixtures(t) {
		t.Run(name, func(t *testing.T) {
			check(t, "unchanged", parseJSON(t, fixture))

			for _, path := range jsonPaths(parseJSON(t, fixture), nil) {
				for change, apply := range mutations {
					message := parseJSON(t, fixture)
					if changeAt(message, path, apply) {
						check(t, fmt.Sprintf("%s at %v", change, path), message)
					}
				}
			}
		})
	}

	// Without these, the test could agree on everything and check very little.
	require.NotZero(t, valid, "some changes should leave a payload valid")
	require.NotZero(t, invalid, "some changes should make a payload invalid")
	require.Subset(t, slices.Collect(maps.Keys(broken)), []Rule{
		RuleRequired, RulePattern, RuleMinItems, RuleMaxItems, RuleUniqueItems, RuleOneOf, RuleC1, RuleC2, RuleC3,
		RuleC4, RuleC5, RuleC6, RuleC7, RuleC8, RuleC9, RuleC10, RuleC11, RuleC12,
	}, "the changes should reach the rules that a JSON message can break")
}

// The known differences between decoding with validation and the schema alone.
func TestValidateSchemaDifferences(t *testing.T) {
	schema := payloadSchema(t)
	message := func(t *testing.T, old, new string) []byte {
		t.Helper()

		data, err := json.Marshal(fullIdentityPayload())
		require.NoError(t, err, "the payload should marshal")
		require.Contains(t, string(data), old, "the payload should have the value to change")
		return []byte(strings.Replace(string(data), old, new, 1))
	}

	t.Run("empty optional value", func(t *testing.T) {
		data := message(t, `"secondaryIdentifier":"Xinli"`, `"secondaryIdentifier":""`)
		require.Error(t, schema.Validate(parseJSON(t, data)), "the schema rejects empty text")

		var payload IdentityPayload
		require.NoError(t, json.Unmarshal(data, &payload), "the message should decode")
		require.NoError(t, payload.Validate(), "an empty optional value is read as missing")
	})

	t.Run("impossible date", func(t *testing.T) {
		data := message(t, `"dateOfBirth":"1984-02-29"`, `"dateOfBirth":"1986-02-30"`)
		require.NoError(t, schema.Validate(parseJSON(t, data)), "the schema only checks the format of a date")

		var payload IdentityPayload
		require.ErrorIs(t, json.Unmarshal(data, &payload), ErrInvalidDate, "decoding checks that the day exists")
	})
}

// payloadSchema is the schema of a whole payload, ready to validate with.
func payloadSchema(t *testing.T) *jsonschema.Resolved {
	t.Helper()

	var bundle jsonschema.Schema
	require.NoError(t, json.Unmarshal(readBundle(t), &bundle), "the schema bundle should parse")

	resolved, err := bundle.Resolve(nil)
	require.NoError(t, err, "the schema should resolve")
	return resolved
}

// parityFixtures is every message that the parity test starts from.
func parityFixtures(t *testing.T) map[string][]byte {
	t.Helper()

	marshal := func(v any) []byte {
		data, err := json.Marshal(v)
		require.NoError(t, err, "the fixture should marshal")
		return data
	}
	fixtures := map[string][]byte{"every field": marshal(fullIdentityPayload())}

	// The full payload has no local-script legal person, no legal originator, and
	// only the street form of an address.
	legal := fullLegalPerson()
	address := Address{AddressType: AddressTypeGeographic, AddressLine: []string{"24 Potential Street"}, Country: "US"}
	legal.GeographicAddresses = []Address{address}
	parties := fullIdentityPayload()
	parties.Originator.OriginatorPersons = []Person{{LegalPerson: &legal}, minimalPerson()}
	fixtures["legal originator"] = marshal(parties)

	for _, name := range []string{"business_example_001.json", "business_example_002.json"} {
		data, err := os.ReadFile(filepath.Join("testdata", "examples", name))
		require.NoError(t, err, "the example should be readable")
		fixtures[name] = data
	}

	// A payload from TRISA, and the deprecated one that is not valid.
	for name, path := range map[string][]string{
		"trisa":            {"trisa", "identity_payload.pb.json"},
		"deprecated trisa": {"trisa", "deprecations", "identity_payload.pb.json"},
	} {
		var msg pb.IdentityPayload
		require.NoError(t, protojson.Unmarshal(readFixture(t, path...), &msg), "the TRISA fixture should decode")
		var payload IdentityPayload
		require.NoError(t, payload.FromProto(&msg), "the TRISA fixture should convert")
		fixtures[name] = marshal(payload)
	}

	return fixtures
}

// parseJSON decodes a message into maps, slices, and values that can be changed.
func parseJSON(t *testing.T, data []byte) any {
	t.Helper()

	var message any
	require.NoError(t, json.Unmarshal(data, &message), "the message should parse")
	return message
}

// jsonPaths is the path of every value in a message, as object keys and list
// indices.
func jsonPaths(value any, path []any) (paths [][]any) {
	if len(path) > 0 {
		paths = append(paths, path)
	}

	switch value := value.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(value)) {
			paths = append(paths, jsonPaths(value[key], append(slices.Clone(path), key))...)
		}
	case []any:
		for i, item := range value {
			paths = append(paths, jsonPaths(item, append(slices.Clone(path), i))...)
		}
	}
	return paths
}

// changeAt replaces the value at path with what apply makes of it, or removes it
// if apply asks for that. It reports false if apply does not fit the value.
func changeAt(message any, path []any, apply func(any) (any, bool)) bool {
	parent := message
	for _, step := range path[:len(path)-1] {
		switch step := step.(type) {
		case string:
			parent = parent.(map[string]any)[step]
		case int:
			parent = parent.([]any)[step]
		}
	}

	switch step := path[len(path)-1].(type) {
	case string:
		object := parent.(map[string]any)
		changed, ok := apply(object[step])
		if !ok {
			return false
		}
		if changed == removed {
			delete(object, step)
		} else {
			object[step] = changed
		}
	case int:
		list := parent.([]any)
		changed, ok := apply(list[step])
		// Items are not removed, only the lists and objects that hold them.
		if !ok || changed == removed {
			return false
		}
		list[step] = changed
	}
	return true
}

// removed is the result of a mutation that takes a value out of its object.
const removed = "\x00removed"

// mutations are the changes made to each value of a fixture.
var mutations = map[string]func(any) (any, bool){
	"remove":                  func(any) (any, bool) { return removed, true },
	"long text":               replaceString(strings.Repeat("A", 600)),
	"non-ASCII text":          replaceString("Zürich"),
	"lowercase text":          replaceString("us"),
	"empty list":              changeList(func([]any) []any { return []any{} }),
	"repeated item":           changeList(func(list []any) []any { return append(list, list[0]) }),
	"many items":              changeList(manyItems),
	"keep only names":         keepOnly("name"),
	"future birth":            replaceMember("dateOfBirth", "1984-02-29", "9999-12-31"),
	"sequence gap":            replaceNumber(7),
	"LEI type":                replaceMember("nationalIdentifierType", "RAID", "LEIX"),
	"unlisted authority":      replaceMember("registrationAuthority", "RA000553", "RA000000"),
	"natural identifier type": replaceMember("nationalIdentifierType", "RAID", "CCPT"),
	"unassigned code":         replaceString("ZZ"),
	"no legal name":           replaceMember("legalPersonNameIdentifierType", "LEGL", "TRAD"),
	"no natural legal name":   replaceMember("nameIdentifierType", "LEGL", "ALIA"),
	"add address lines": addMember("streetName", "addressLine",
		[]any{"24 Potential Street"}),
}

// replaceString replaces any text with another.
func replaceString(text string) func(any) (any, bool) {
	return func(value any) (any, bool) {
		_, ok := value.(string)
		return text, ok
	}
}

// replaceNumber replaces any number with another.
func replaceNumber(number float64) func(any) (any, bool) {
	return func(value any) (any, bool) {
		_, ok := value.(float64)
		return number, ok
	}
}

// changeList changes a list that has at least one item.
func changeList(change func([]any) []any) func(any) (any, bool) {
	return func(value any) (any, bool) {
		list, ok := value.([]any)
		if !ok || len(list) == 0 {
			return nil, false
		}
		return change(list), true
	}
}

// manyItems makes a list of text longer than any limit, without repeating one.
func manyItems(list []any) []any {
	if _, ok := list[0].(string); !ok {
		return list
	}
	for i := range 8 {
		list = append(list, "item "+strconv.Itoa(i))
	}
	return list
}

// keepOnly removes every other member of an object that has the named one.
func keepOnly(name string) func(any) (any, bool) {
	return func(value any) (any, bool) {
		object, ok := value.(map[string]any)
		if !ok || object[name] == nil {
			return nil, false
		}
		return map[string]any{name: object[name]}, true
	}
}

// replaceMember changes a member of an object that has the given value.
func replaceMember(name, old, text string) func(any) (any, bool) {
	return func(value any) (any, bool) {
		object, ok := value.(map[string]any)
		if !ok || object[name] != old {
			return nil, false
		}
		object[name] = text
		return object, true
	}
}

// addMember adds a member to an object that has another one.
func addMember(has, name string, member any) func(any) (any, bool) {
	return func(value any) (any, bool) {
		object, ok := value.(map[string]any)
		if !ok || object[has] == nil {
			return nil, false
		}
		object[name] = member
		return object, true
	}
}
