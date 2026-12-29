package ivms

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
)

func TestNationalIdentification(t *testing.T) {
	full := NationalIdentification{
		NationalIdentifier:     "446005",
		NationalIdentifierType: NationalIdentifierRegistrationAuthority,
		CountryOfIssue:         "TZ",
		RegistrationAuthority:  "RA000553",
	}

	testSchemaFields(t, "nationalIdentification", full)

	t.Run("schema", func(t *testing.T) {
		require.NoError(t, validateSchema(t, "nationalIdentification", full), "a full identification should be valid")
		require.Error(t, validateSchema(t, "nationalIdentification", NationalIdentification{}), "an empty identification should be invalid")
	})
}

func TestDateAndPlaceOfBirth(t *testing.T) {
	const definition = "naturalPerson#/properties/dateAndPlaceOfBirth"
	full := DateAndPlaceOfBirth{
		DateOfBirth:  NewDate(1984, time.February, 29),
		PlaceOfBirth: "Walnut, California",
	}

	testSchemaFields(t, definition, full)

	t.Run("schema", func(t *testing.T) {
		require.NoError(t, validateSchema(t, definition, full), "a full value should be valid")
		require.Error(t, validateSchema(t, definition, DateAndPlaceOfBirth{}), "an unset date should be invalid")
	})
}

func TestNationalIdentificationProto(t *testing.T) {
	native := NationalIdentification{
		NationalIdentifierType: NationalIdentifierLEI,
		NationalIdentifier:     "5493004YBI24IF4TIP92",
		CountryOfIssue:         "US",
		RegistrationAuthority:  "RA000553",
	}
	msg := &pb.NationalIdentification{
		NationalIdentifierType: pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_LEIX,
		NationalIdentifier:     "5493004YBI24IF4TIP92",
		CountryOfIssue:         "US",
		RegistrationAuthority:  "RA000553",
	}

	testConversion(t, native, msg)

	t.Run("empty", func(t *testing.T) {
		_, err := NationalIdentification{}.Proto()
		require.ErrorIs(t, err, ErrUnknownCode, "a missing type should not become MISC")
		require.ErrorContains(t, err, "nationalIdentifierType:", "the error should name the field")
	})

	t.Run("unknown enum", func(t *testing.T) {
		got := native
		err := got.FromProto(&pb.NationalIdentification{NationalIdentifierType: 99})
		require.ErrorIs(t, err, ErrUnknownCode, "an unknown number should be rejected")
		require.Equal(t, native, got, "the identification should be unchanged on an error")
	})
}

func TestDateAndPlaceOfBirthProto(t *testing.T) {
	native := DateAndPlaceOfBirth{DateOfBirth: NewDate(1992, time.October, 4), PlaceOfBirth: "West Islip, NY"}
	msg := &pb.DateAndPlaceOfBirth{DateOfBirth: "1992-10-04", PlaceOfBirth: "West Islip, NY"}

	testConversion(t, native, msg)

	t.Run("empty", func(t *testing.T) {
		got, err := DateAndPlaceOfBirth{}.Proto()
		require.NoError(t, err, "an empty value should convert")
		require.Equal(t, &pb.DateAndPlaceOfBirth{}, got, "no field should be set")
	})

	t.Run("invalid date", func(t *testing.T) {
		got := native
		err := got.FromProto(&pb.DateAndPlaceOfBirth{DateOfBirth: "04/10/1992"})
		require.ErrorIs(t, err, ErrInvalidDate, "a date in the wrong format should be rejected")
		require.ErrorContains(t, err, "dateOfBirth:", "the error should name the field")
		require.Equal(t, native, got, "the value should be unchanged on an error")

		_, err = DateAndPlaceOfBirth{DateOfBirth: NewDate(10000, time.January, 1)}.Proto()
		require.ErrorIs(t, err, ErrInvalidDate, "a five digit year should be rejected")
	})
}
