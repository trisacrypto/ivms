package ivms

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// schemaCodes returns the values the bundled IVMS 101.2023 schema allows for a
// code list definition in its datatypes.
func schemaCodes(t *testing.T, definition string) []string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", "ivms101.bundle.json"))
	require.NoError(t, err, "the schema bundle should be readable")

	var bundle struct {
		Defs map[string]struct {
			Defs map[string]struct {
				OneOf []struct {
					Const string `json:"const"`
				} `json:"oneOf"`
			} `json:"$defs"`
		} `json:"$defs"`
	}
	require.NoError(t, json.Unmarshal(data, &bundle), "the schema bundle should parse")

	var codes []string
	for _, item := range bundle.Defs["https://www.intervasp.org/schemas/101.2023/datatypes"].Defs[definition].OneOf {
		codes = append(codes, item.Const)
	}

	require.NotEmpty(t, codes, "the schema should define codes for %s", definition)
	return codes
}

// testCodeList checks a code type against the schema definition of the same
// name, then decodes and encodes each code and rejects values not on the list.
func testCodeList[T ~string](t *testing.T, definition string, list []T) {
	t.Run(definition, func(t *testing.T) {
		codes := make([]string, 0, len(list))
		for _, code := range list {
			codes = append(codes, string(code))
		}
		require.ElementsMatch(t, schemaCodes(t, definition), codes, "the Go codes should be exactly the schema codes")

		t.Run("round trip", func(t *testing.T) {
			for _, code := range codes {
				data, err := json.Marshal(code)
				require.NoError(t, err, "code %q should marshal as a string", code)

				var decoded T
				require.NoError(t, json.Unmarshal(data, &decoded), "code %q should decode", code)

				encoded, err := json.Marshal(decoded)
				require.NoError(t, err, "code %q should encode", code)
				require.JSONEq(t, string(data), string(encoded), "code %q should encode as itself", code)
			}
		})

		t.Run("rejected", func(t *testing.T) {
			for _, input := range []string{`""`, `"NOPE"`, `" LEGL"`, `"Legl"`} {
				decoded := T("unchanged")
				err := json.Unmarshal([]byte(input), &decoded)
				require.ErrorIs(t, err, ErrUnknownCode, "%s should be an unknown code", input)
				require.Equal(t, T("unchanged"), decoded, "%s should not change the value", input)
			}
		})

		t.Run("not a string", func(t *testing.T) {
			var decoded T
			require.Error(t, json.Unmarshal([]byte(`101`), &decoded), "a JSON number should not decode as a code")
		})
	})
}

// TestCodeLists covers the decoding of every code type.
func TestCodeLists(t *testing.T) {
	testCodeList(t, "NaturalPersonNameTypeCode", naturalPersonNameTypeCodes)
	testCodeList(t, "LegalPersonNameTypeCode", legalPersonNameTypeCodes)
	testCodeList(t, "AddressTypeCode", addressTypeCodes)
	testCodeList(t, "NationalIdentifierTypeCode", nationalIdentifierTypeCodes)
	testCodeList(t, "TransliterationMethodCode", transliterationMethodCodes)
	testCodeList(t, "PayloadVersionCode", payloadVersionCodes)
}
