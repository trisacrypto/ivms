package ivms

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/x/country"
)

func TestValidCountryCode(t *testing.T) {
	testCases := []struct {
		name string
		code string
		want bool
	}{
		{"valid US", "US", true},
		{"valid GB", "GB", true},
		{"valid JP", "JP", true},
		{"lowercase rejected", "us", false},
		{"alpha-3 rejected", "USA", false},
		{"numeric rejected", "840", false},
		{"single letter rejected", "U", false},
		{"empty rejected", "", false},
		{"unassigned code rejected", "ZZ", false},
		{"unknown code XX rejected", "XX", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ValidCountryCode(tc.code), "ValidCountryCode(%q) should be %t", tc.code, tc.want)
		})
	}
}

func TestValidCountryCodeOrXX(t *testing.T) {
	testCases := []struct {
		name string
		code string
		want bool
	}{
		{"valid US", "US", true},
		{"unknown code XX accepted", "XX", true},
		{"lowercase xx rejected", "xx", false},
		{"lowercase us rejected", "us", false},
		{"alpha-3 rejected", "USA", false},
		{"unassigned code rejected", "ZZ", false},
		{"empty rejected", "", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ValidCountryCodeOrXX(tc.code), "ValidCountryCodeOrXX(%q) should be %t", tc.code, tc.want)
		})
	}
}

// TestValidCountryCodeMatchesDataset checks that every country in the
// go.rtnl.ai/x/country dataset is accepted, so that a change in the dependency
// that renames or drops codes is caught by the tests.
func TestValidCountryCodeMatchesDataset(t *testing.T) {
	countries := country.Countries()
	require.NotEmpty(t, countries, "the country dataset should not be empty")

	for _, c := range countries {
		require.True(t, ValidCountryCode(c.Alpha2), "dataset country %q should be a valid country code", c.Alpha2)
	}
}

// TestCountryConstraint checks the C3 constraint on every country field.
func TestCountryConstraint(t *testing.T) {
	t.Run("address country", func(t *testing.T) {
		valid := func() Address {
			return Address{AddressType: AddressTypeHome, AddressLine: []string{"24 Potential Street"}, Country: "US"}
		}
		testCountryField(t, "address", valid, "country", false, func(a *Address, code string) { a.Country = code })
	})

	t.Run("country of issue", func(t *testing.T) {
		valid := func() NationalIdentification {
			return NationalIdentification{NationalIdentifierType: NationalIdentifierPassport, NationalIdentifier: "446005"}
		}
		testCountryField(t, "nationalIdentification", valid, "countryOfIssue", true,
			func(n *NationalIdentification, code string) { n.CountryOfIssue = code })
	})

	t.Run("country of residence", func(t *testing.T) {
		testCountryField(t, "naturalPerson", fullNaturalPerson, "countryOfResidence", true,
			func(p *NaturalPerson, code string) { p.CountryOfResidence = code })
	})

	t.Run("country of registration", func(t *testing.T) {
		testCountryField(t, "legalPerson", fullLegalPerson, "countryOfRegistration", true,
			func(p *LegalPerson, code string) { p.CountryOfRegistration = code })
	})
}

// testCountryField checks the codes that one country field accepts.
func testCountryField[T Validator](t *testing.T, definition string, valid func() T, field string, allowsXX bool, set func(*T, string)) {
	t.Helper()

	use := func(code string) func(*T) {
		return func(value *T) { set(value, code) }
	}
	unknown := []failure{{field, RuleC3}}

	cases := []validationCase[T]{
		{name: "assigned code", change: use("GB")},
		{name: "unassigned code", change: use("ZZ"), failures: unknown},
		{name: "XX", change: use("XX"), failures: unknown},
	}
	if allowsXX {
		cases[len(cases)-1].failures = nil
	}

	testValidate(t, definition, valid, cases)
}
