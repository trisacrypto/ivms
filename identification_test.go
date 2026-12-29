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

func TestNationalIdentificationValidate(t *testing.T) {
	valid := func() NationalIdentification {
		return NationalIdentification{
			NationalIdentifierType: NationalIdentifierPassport,
			NationalIdentifier:     "123456789",
		}
	}

	cases := []validationCase[NationalIdentification]{
		{name: "required fields only"},
		{
			name: "every field",
			change: func(n *NationalIdentification) {
				n.CountryOfIssue, n.RegistrationAuthority = "XX", "RA000001"
			},
		},
		{
			name:     "no type",
			change:   func(n *NationalIdentification) { n.NationalIdentifierType = "" },
			failures: []failure{{"nationalIdentifierType", RuleRequired}},
		},
		{
			name:     "unknown type",
			change:   func(n *NationalIdentification) { n.NationalIdentifierType = "NONE" },
			failures: []failure{{"nationalIdentifierType", RuleCode}},
		},
		{
			name:     "no identifier",
			change:   func(n *NationalIdentification) { n.NationalIdentifier = "" },
			failures: []failure{{"nationalIdentifier", RuleRequired}},
		},
		{
			name:     "country of issue name",
			change:   func(n *NationalIdentification) { n.CountryOfIssue = "France" },
			failures: []failure{{"countryOfIssue", RulePattern}},
		},
		{
			name:     "short registration authority",
			change:   func(n *NationalIdentification) { n.RegistrationAuthority = "RA00001" },
			failures: []failure{{"registrationAuthority", RulePattern}},
		},
		{
			name:     "registration authority without its prefix",
			change:   func(n *NationalIdentification) { n.RegistrationAuthority = "00000001" },
			failures: []failure{{"registrationAuthority", RulePattern}},
		},
		{
			name:   "listed registration authority",
			change: func(n *NationalIdentification) { n.RegistrationAuthority = "RA000553" },
		},
		{
			name:     "unlisted registration authority",
			change:   func(n *NationalIdentification) { n.RegistrationAuthority = "RA000000" },
			failures: []failure{{"registrationAuthority", RuleC10}},
		},
	}
	cases = append(cases, textCases("nationalIdentifier", 35, func(n *NationalIdentification, s string) { n.NationalIdentifier = s })...)

	testValidate(t, "nationalIdentification", valid, cases)
}

func TestDateAndPlaceOfBirthValidate(t *testing.T) {
	const definition = "naturalPerson#/properties/dateAndPlaceOfBirth"

	valid := func() DateAndPlaceOfBirth {
		return DateAndPlaceOfBirth{DateOfBirth: NewDate(1986, time.June, 2), PlaceOfBirth: "Knoxville"}
	}

	cases := []validationCase[DateAndPlaceOfBirth]{
		{name: "valid"},
		{
			name:     "no date",
			change:   func(d *DateAndPlaceOfBirth) { d.DateOfBirth = Date{} },
			failures: []failure{{"dateOfBirth", RuleRequired}},
		},
		{
			name:     "no place",
			change:   func(d *DateAndPlaceOfBirth) { d.PlaceOfBirth = "" },
			failures: []failure{{"placeOfBirth", RuleRequired}},
		},
	}
	cases = append(cases, textCases("placeOfBirth", 70, func(d *DateAndPlaceOfBirth, s string) { d.PlaceOfBirth = s })...)

	testValidate(t, definition, valid, cases)

	t.Run("date in past", func(t *testing.T) {
		// The clock is early on the 16th two hours east of UTC, where it is still
		// the 15th.
		setClock(t, time.Date(2026, time.June, 16, 1, 0, 0, 0, time.FixedZone("", 2*60*60)))

		born := func(year int, month time.Month, day int) func(*DateAndPlaceOfBirth) {
			return func(d *DateAndPlaceOfBirth) { d.DateOfBirth = NewDate(year, month, day) }
		}
		past := []failure{{"dateOfBirth", RuleC2}}

		testValidate(t, definition, valid, []validationCase[DateAndPlaceOfBirth]{
			{name: "yesterday", change: born(2026, time.June, 14)},
			{name: "today", change: born(2026, time.June, 15), failures: past},
			{name: "tomorrow", change: born(2026, time.June, 16), failures: past},
			{name: "a later year", change: born(2027, time.January, 1), failures: past},
			{
				// Midnight here is an instant before today starts in UTC.
				name: "today in a time zone ahead of UTC",
				change: func(d *DateAndPlaceOfBirth) {
					d.DateOfBirth = Date{Time: time.Date(2026, time.June, 15, 0, 0, 0, 0, time.FixedZone("", 2*60*60))}
				},
				failures: past,
			},
		})
	})

	// Such a date cannot be encoded, so there is nothing for the schema to check.
	t.Run("year out of range", func(t *testing.T) {
		value := valid()
		value.DateOfBirth = NewDate(10000, time.January, 1)
		requireFailures(t, value.Validate(), failure{"dateOfBirth", RuleDate})
	})
}

// setClock makes validation take the given time as the current time until the
// test ends. Tests that use it must not run in parallel.
func setClock(t *testing.T, current time.Time) {
	t.Helper()

	previous := now
	now = func() time.Time { return current }
	t.Cleanup(func() { now = previous })
}
