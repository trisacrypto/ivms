package ivms

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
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

// testCodeEnums checks a mapping table from both sides: every code of the list
// maps to the enum value with the matching name and back, and every enum value
// either has a code or is listed as unmapped and returns an error.
func testCodeEnums[C ~string, E ~int32](t *testing.T, list []C, enums map[C]E, names map[int32]string, prefix string, unmapped ...E) {
	t.Helper()

	t.Run("to protobuf", func(t *testing.T) {
		require.Len(t, enums, len(list), "the table should have exactly the codes of the list")

		for _, code := range list {
			enum, err := codeToProto(code, enums)
			require.NoError(t, err, "%q should map to an enum value", code)

			// The enum names end with the code in uppercase, with no periods.
			want := prefix + strings.ToUpper(strings.ReplaceAll(string(code), ".", "_"))
			require.Equal(t, want, names[int32(enum)], "%q should map to the enum value of the same name", code)

			back, err := codeFromProto(enum, enums)
			require.NoError(t, err, "the enum value of %q should map back", code)
			require.Equal(t, code, back, "%q should survive a round trip", code)
		}
	})

	t.Run("from protobuf", func(t *testing.T) {
		var missing []E
		for number := range names {
			if _, err := codeFromProto(E(number), enums); err != nil {
				require.ErrorIs(t, err, ErrUnknownCode, "value %d should fail as an unknown code", number)
				missing = append(missing, E(number))
			}
		}
		require.ElementsMatch(t, unmapped, missing, "only the expected enum values should have no code")
	})

	t.Run("unknown values", func(t *testing.T) {
		for _, number := range []E{-1, E(len(names))} {
			_, err := codeFromProto(number, enums)
			require.ErrorIs(t, err, ErrUnknownCode, "undefined value %d should be rejected", number)
		}

		for _, code := range []C{"", "NOPE", C(strings.ToTitle(string(list[0])) + " ")} {
			_, err := codeToProto(code, enums)
			require.ErrorIs(t, err, ErrUnknownCode, "%q should be rejected", code)
		}
	})
}

func TestCodeEnums(t *testing.T) {
	t.Run("natural person name type", func(t *testing.T) {
		testCodeEnums(t, naturalPersonNameTypeCodes, naturalPersonNameTypeEnums,
			pb.NaturalPersonNameTypeCode_name, "NATURAL_PERSON_NAME_TYPE_CODE_")
	})

	t.Run("legal person name type", func(t *testing.T) {
		testCodeEnums(t, legalPersonNameTypeCodes, legalPersonNameTypeEnums,
			pb.LegalPersonNameTypeCode_name, "LEGAL_PERSON_NAME_TYPE_CODE_",
			pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_MISC)
	})

	t.Run("address type", func(t *testing.T) {
		testCodeEnums(t, addressTypeCodes, addressTypeEnums,
			pb.AddressTypeCode_name, "ADDRESS_TYPE_CODE_",
			pb.AddressTypeCode_ADDRESS_TYPE_CODE_MISC)
	})

	t.Run("national identifier type", func(t *testing.T) {
		testCodeEnums(t, nationalIdentifierTypeCodes, nationalIdentifierTypeEnums,
			pb.NationalIdentifierTypeCode_name, "NATIONAL_IDENTIFIER_TYPE_CODE_")
	})

	t.Run("transliteration method", func(t *testing.T) {
		testCodeEnums(t, transliterationMethodCodes, transliterationMethodEnums,
			pb.TransliterationMethodCode_name, "TRANSLITERATION_METHOD_CODE_")
	})

	t.Run("payload version", func(t *testing.T) {
		testCodeEnums(t, payloadVersionCodes, payloadVersionEnums,
			pb.PayloadVersionCode_name, "PAYLOAD_VERSION_CODE_",
			pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_UNSPECIFIED)
	})
}

// testParseCode checks that a Parse function accepts every code and protocol
// buffer name of its list in any case, and nothing else.
func testParseCode[C ~string, E interface {
	~int32
	String() string
}](t *testing.T, parse func(string) (C, error), codes []C, enums map[C]E) {
	t.Helper()

	for _, code := range codes {
		name := enums[code].String()
		for _, input := range []string{
			string(code), strings.ToLower(string(code)), strings.ToUpper(string(code)),
			name, strings.ToLower(name),
		} {
			actual, err := parse(input)
			require.NoError(t, err, "%q should name a code", input)
			require.Equal(t, code, actual, "%q should parse to its code", input)
		}
	}

	prefix := strings.TrimSuffix(enums[codes[0]].String(), strings.ToUpper(string(codes[0])))
	for _, input := range []string{"", "FOO", prefix, prefix + "FOO", " " + string(codes[0])} {
		actual, err := parse(input)
		require.ErrorIs(t, err, ErrUnknownCode, "%q should not name a code", input)
		require.Empty(t, actual, "a failed parse should return no code")
	}
}

func TestParseCodes(t *testing.T) {
	t.Run("NaturalPersonNameType", func(t *testing.T) {
		testParseCode(t, ParseNaturalPersonNameTypeCode, naturalPersonNameTypeCodes, naturalPersonNameTypeEnums)
	})

	t.Run("LegalPersonNameType", func(t *testing.T) {
		testParseCode(t, ParseLegalPersonNameTypeCode, legalPersonNameTypeCodes, legalPersonNameTypeEnums)
	})

	t.Run("AddressType", func(t *testing.T) {
		testParseCode(t, ParseAddressTypeCode, addressTypeCodes, addressTypeEnums)
	})

	t.Run("NationalIdentifierType", func(t *testing.T) {
		testParseCode(t, ParseNationalIdentifierTypeCode, nationalIdentifierTypeCodes, nationalIdentifierTypeEnums)
	})

	t.Run("TransliterationMethod", func(t *testing.T) {
		testParseCode(t, ParseTransliterationMethodCode, transliterationMethodCodes, transliterationMethodEnums)
	})

	t.Run("NotInIVMS101", func(t *testing.T) {
		// The protocol buffers have these values, but the code lists do not.
		_, err := ParseAddressTypeCode("MISC")
		require.ErrorIs(t, err, ErrUnknownCode, "MISC is not an address type")

		_, err = ParseLegalPersonNameTypeCode("LEGAL_PERSON_NAME_TYPE_CODE_MISC")
		require.ErrorIs(t, err, ErrUnknownCode, "MISC is not a legal person name type")
	})
}
