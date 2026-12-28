package ivms

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidRegistrationAuthority(t *testing.T) {
	testCases := []struct {
		name string
		code string
		want bool
	}{
		{"valid registration authority", "RA000553", true},
		{"valid low number", "RA000001", true},
		{"placeholder code on the list", "RA777777", true},
		{"well formed but not on the list", "RA999998", false},
		{"well formed but zero", "RA000000", false},
		{"lowercase prefix rejected", "ra000553", false},
		{"missing prefix rejected", "000553", false},
		{"too short rejected", "RA55", false},
		{"too long rejected", "RA0005530", false},
		{"non-digit rejected", "RA00055A", false},
		{"leading space rejected", " RA000553", false},
		{"trailing space rejected", "RA000553 ", false},
		{"empty rejected", "", false},
		{"wrong prefix rejected", "XX000553", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ValidRegistrationAuthority(tc.code), "ValidRegistrationAuthority(%q) should be %t", tc.code, tc.want)
		})
	}
}

// TestRegistrationAuthorityDataset checks the embedded list itself: it should
// not be empty, and every entry should have the RegistrationAuthority format.
// It catches a corrupt or truncated data file before the lookups rely on it.
func TestRegistrationAuthorityDataset(t *testing.T) {
	codes := registrationAuthorityCodes()
	require.Greater(t, len(codes), 1000, "the GLEIF list should have more than a thousand codes")

	for code := range codes {
		require.True(t, isRegistrationAuthorityFormat(code), "embedded code %q should have the RA000000 format", code)
	}

	require.True(t, strings.HasPrefix(gleifRegistrationAuthorities, "# GLEIF Registration Authorities List"), "the embedded data should start with its header")
}
