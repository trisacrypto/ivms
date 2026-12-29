package ivms

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// fixtureNames is the name of every JSON file in a directory of testdata.
func fixtureNames(t *testing.T, dir string) []string {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join("testdata", dir, "*.json"))
	require.NoError(t, err, "the glob should be a valid pattern")
	require.NotEmpty(t, paths, "testdata/%s should hold fixtures", dir)

	names := make([]string, 0, len(paths))
	for _, path := range paths {
		names = append(names, filepath.Base(path))
	}
	return names
}

// notSchemaValid is the schema example that is not a valid IVMS 101.2023 message,
// as testdata/README.md explains.
const notSchemaValid = "ivmsvalidator.json"

// TestValidFixtures checks that each schema example and each fixture in
// testdata/valid is accepted by both [IdentityPayload.Validate] and the JSON
// schema.
func TestValidFixtures(t *testing.T) {
	schema := payloadSchema(t)

	for _, dir := range []string{"examples", "valid"} {
		for _, name := range fixtureNames(t, dir) {
			if name == notSchemaValid {
				continue
			}

			t.Run(dir+"/"+name, func(t *testing.T) {
				data := readFixture(t, dir, name)
				require.NoError(t, schema.Validate(parseJSON(t, data)), "the fixture should pass the schema")

				var payload IdentityPayload
				require.NoError(t, json.Unmarshal(data, &payload), "the fixture should decode")
				require.NoError(t, payload.Validate(), "the fixture should meet every constraint")
			})
		}
	}
}

// TestInvalidFixtures checks that each fixture in testdata/invalid fails for the
// rule that its name starts with, and nothing else.
func TestInvalidFixtures(t *testing.T) {
	// Validate reports these with the path of the value and the rule.
	invalid := map[string][]brokenRule{
		"required-place-of-birth.json":                    {{"originator.originatorPerson[0].naturalPerson.dateAndPlaceOfBirth.placeOfBirth", RuleRequired}},
		"pattern-non-ascii-name.json":                     {{"originator.originatorPerson[0].naturalPerson.name.nameIdentifier[0].primaryIdentifier", RulePattern}},
		"maxLength-primary-identifier.json":               {{"originator.originatorPerson[0].naturalPerson.name.nameIdentifier[0].primaryIdentifier", RuleMaxLength}},
		"minItems-no-originator.json":                     {{"originator.originatorPerson", RuleMinItems}},
		"maxItems-address-lines.json":                     {{"originator.originatorPerson[0].naturalPerson.geographicAddress[0].addressLine", RuleMaxItems}},
		"uniqueItems-account-number.json":                 {{"beneficiary.beneficiaryPerson[0].accountNumber[1]", RuleUniqueItems}},
		"C1-originator-without-identification.json":       {{"originator.originatorPerson[0].naturalPerson", RuleC1}},
		"C2-date-of-birth-in-future.json":                 {{"originator.originatorPerson[0].naturalPerson.dateAndPlaceOfBirth.dateOfBirth", RuleC2}},
		"C3-unassigned-country.json":                      {{"originator.originatorPerson[0].naturalPerson.countryOfResidence", RuleC3}},
		"C4-legal-originator-without-identification.json": {{"originator.originatorPerson[0].legalPerson", RuleC4}},
		"C5-legal-person-without-legal-name.json":         {{"beneficiary.beneficiaryPerson[0].legalPerson.name.nameIdentifier", RuleC5}},
		"C6-natural-person-without-legal-name.json":       {{"originator.originatorPerson[0].naturalPerson.name.nameIdentifier", RuleC6}},
		"C7-legal-person-passport.json":                   {{"originator.originatorPerson[0].legalPerson.nationalIdentification.nationalIdentifierType", RuleC7}},
		"C8-address-with-only-town.json":                  {{"originator.originatorPerson[0].naturalPerson.geographicAddress[0]", RuleC8}},
		"C9-legal-person-without-authority.json":          {{"originator.originatorPerson[0].legalPerson.nationalIdentification.registrationAuthority", RuleC9}},
		"C10-unlisted-authority.json":                     {{"originator.originatorPerson[0].legalPerson.nationalIdentification.registrationAuthority", RuleC10}},
		"C11-lei-checksum.json":                           {{"originator.originatorPerson[0].legalPerson.nationalIdentification.nationalIdentifier", RuleC11}},
		"C12-sequence-gap.json":                           {{"transferPath.transferPath[0].sequence", RuleC12}},
		// A sequence number too large for the schema is also past the end of the
		// path.
		"range-sequence.json": {
			{"transferPath.transferPath[0].sequence", RuleRange},
			{"transferPath.transferPath[0].sequence", RuleC12},
		},
	}

	// Decoding rejects these, so they never reach Validate.
	undecodable := map[string]struct {
		err error
		// Whether the schema rejects the fixture too. It only checks the format
		// of a date.
		schema bool
	}{
		"enum-name-type.json":          {err: ErrUnknownCode, schema: true},
		"date-not-a-calendar-day.json": {err: ErrInvalidDate},
		"oneOf-both-persons.json":      {err: ErrInvalidPerson, schema: true},
	}

	schema := payloadSchema(t)
	var tested []string

	for name, want := range invalid {
		tested = append(tested, name)

		t.Run(name, func(t *testing.T) {
			data := readFixture(t, "invalid", name)
			require.True(t, strings.HasPrefix(name, string(want[0].rule)+"-"), "the name should start with the rule")

			var payload IdentityPayload
			require.NoError(t, json.Unmarshal(data, &payload), "the fixture should decode")

			err := payload.Validate()
			errs, ok := errors.AsType[ValidationErrors](err)
			require.True(t, ok, "the fixture should be invalid: %v", err)

			var got []brokenRule
			for _, e := range errs {
				got = append(got, brokenRule{e.Path, e.Rule})
			}
			require.ElementsMatch(t, want, got, "only the labeled rule should be broken")

			schemaErr := schema.Validate(parseJSON(t, data))
			require.Equal(t, brokeKeywords(err), schemaErr != nil, "the schema should reject what breaks its keywords: %v", schemaErr)
		})
	}

	for name, want := range undecodable {
		tested = append(tested, name)

		t.Run(name, func(t *testing.T) {
			data := readFixture(t, "invalid", name)

			var payload IdentityPayload
			require.ErrorIs(t, json.Unmarshal(data, &payload), want.err, "decoding should reject the fixture")

			schemaErr := schema.Validate(parseJSON(t, data))
			require.Equal(t, want.schema, schemaErr != nil, "unexpected schema result: %v", schemaErr)
		})
	}

	t.Run("every fixture is tested", func(t *testing.T) {
		names := fixtureNames(t, "invalid")
		slices.Sort(tested)
		slices.Sort(names)
		require.Equal(t, names, tested, "each fixture needs an expected failure")
	})

	t.Run("every rule has a fixture", func(t *testing.T) {
		for rule := range ruleErrors {
			require.True(t, slices.ContainsFunc(tested, func(name string) bool {
				return strings.HasPrefix(name, string(rule)+"-")
			}), "rule %s should have a fixture", rule)
		}
	})
}
