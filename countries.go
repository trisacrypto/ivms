package ivms

import "go.rtnl.ai/x/country"

// unknownCountry is the code the IVMS 101.2023 CountryCode type accepts for an
// unknown State, other entity, or organization. It is not an ISO 3166-1 code.
const unknownCountry = "XX"

// ValidCountryCode reports whether code is an ISO 3166-1 alpha-2 country code.
// The check is case sensitive: the code must be two uppercase letters, so "us"
// is not valid. The unknown-country code "XX" is not accepted here; use
// ValidCountryCodeOrXX for fields that allow it, such as countryOfIssue and
// countryOfResidence.
func ValidCountryCode(code string) bool {
	_, err := country.Alpha2(code)
	return err == nil
}

// ValidCountryCodeOrXX reports whether code is an ISO 3166-1 alpha-2 country
// code or the unknown-country code "XX". It is the check for fields that allow
// XX, such as countryOfIssue and countryOfResidence.
func ValidCountryCodeOrXX(code string) bool {
	return code == unknownCountry || ValidCountryCode(code)
}
