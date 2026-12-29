package ivms

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
)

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

func TestDateToProto(t *testing.T) {
	t.Run("date", func(t *testing.T) {
		text, err := dateToProto(NewDate(1992, time.October, 4))
		require.NoError(t, err, "a date should convert")
		require.Equal(t, "1992-10-04", text, "the date should be written as YYYY-MM-DD")
	})

	t.Run("zero", func(t *testing.T) {
		text, err := dateToProto(Date{})
		require.NoError(t, err, "the zero date should convert")
		require.Empty(t, text, "the zero date should leave the field unset")
	})

	t.Run("year out of range", func(t *testing.T) {
		_, err := dateToProto(NewDate(10000, time.January, 1))
		require.ErrorIs(t, err, ErrInvalidDate, "a five digit year should be rejected")
	})
}

func TestDateFromProto(t *testing.T) {
	t.Run("date", func(t *testing.T) {
		date, err := dateFromProto("1992-10-04")
		require.NoError(t, err, "a date should convert")
		require.Equal(t, NewDate(1992, time.October, 4), date, "the date should be parsed")
	})

	t.Run("empty", func(t *testing.T) {
		date, err := dateFromProto("")
		require.NoError(t, err, "an unset field should convert")
		require.True(t, date.IsZero(), "an unset field should give the zero date")
	})

	t.Run("invalid", func(t *testing.T) {
		for _, text := range []string{"1992-13-01", "1992-02-30", "04/10/1992", "1992-10-04T00:00:00Z", "0001-01-01", " "} {
			_, err := dateFromProto(text)
			require.ErrorIs(t, err, ErrInvalidDate, "%q should be rejected", text)
		}
	})
}
