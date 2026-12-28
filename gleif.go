package ivms

import (
	_ "embed"
	"strings"
	"sync"
)

// gleifRegistrationAuthorities is the GLEIF Registration Authorities List,
// one code per line, as written by the refresh command in internal/refresh.
//
//go:embed data/gleif-ra.txt
var gleifRegistrationAuthorities string

// registrationAuthorityCodes parses the embedded list once, on first use.
var registrationAuthorityCodes = sync.OnceValue(func() map[string]struct{} {
	codes := make(map[string]struct{})
	for line := range strings.SplitSeq(gleifRegistrationAuthorities, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		codes[line] = struct{}{}
	}
	return codes
})

// ValidRegistrationAuthority reports whether code is on the GLEIF Registration
// Authorities List. A valid code is "RA" followed by six digits, such as
// RA000553, and must also be on the list. The check is case sensitive.
func ValidRegistrationAuthority(code string) bool {
	if !isRegistrationAuthorityFormat(code) {
		return false
	}
	_, ok := registrationAuthorityCodes()[code]
	return ok
}

// isRegistrationAuthorityFormat reports whether code is "RA" followed by exactly
// six ASCII digits, the format of the RegistrationAuthority schema type.
func isRegistrationAuthorityFormat(code string) bool {
	if len(code) != 8 || !strings.HasPrefix(code, "RA") {
		return false
	}
	for i := 2; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	return true
}
