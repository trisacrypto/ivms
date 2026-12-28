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
