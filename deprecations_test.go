package ivms

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

//msgp:ignore brokenRule

// brokenRule is a rule that a fixture breaks and the path of the value that does.
type brokenRule struct {
	path string
	rule Rule
}

// loadDeprecated loads JSON written by TRISA's types.
func loadDeprecated[T legacyValue](data []byte) (Validator, error) {
	value := new(T)
	if err := UnmarshalLegacyJSON(data, value); err != nil {
		return nil, err
	}
	return any(value).(Validator), nil
}

// loadNationalIdentification loads a type that [UnmarshalLegacyJSON] does not
// take, since TRISA wrote it as the schema does.
func loadNationalIdentification(data []byte) (Validator, error) {
	value := &NationalIdentification{}
	if err := json.Unmarshal(data, value); err != nil {
		return nil, err
	}
	return value, nil
}

// TestDeprecatedFixtures checks why each fixture in testdata/trisa/deprecations
// is not valid IVMS 101.2023. TRISA's own types wrote them, so older nodes can
// still send data like this. Each has a valid replacement in testdata/trisa.
func TestDeprecatedFixtures(t *testing.T) {
	fixtures := []struct {
		name string
		// The valid fixture in testdata/trisa that replaces it.
		fixed    string
		reason   string
		load     func([]byte) (Validator, error)
		loadErr  error
		failures []brokenRule
		// The schema definition of the value, and whether it rejects the value
		// too. The constraints C1–C12 are only comments in the schema.
		definition string
		schema     bool
	}{
		{
			name:       "person_legal_person.json",
			fixed:      "person_legal_person.json",
			reason:     "the LEI has a wrong checksum",
			load:       loadDeprecated[Person],
			failures:   []brokenRule{{"legalPerson.nationalIdentification.nationalIdentifier", RuleC11}},
			definition: "person",
		},
		{
			name:    "person_both_persons.json",
			fixed:   "person_natural_person.json",
			reason:  "the person is both a natural and a legal person",
			load:    loadDeprecated[Person],
			loadErr: ErrInvalidPerson,
		},
		{
			name:   "identity_payload.pb.json",
			fixed:  "identity_payload.pb.json",
			reason: "a country is a name rather than a code, and the VASPs have LEIs with wrong checksums, countries of issue, and registration authorities",
			load:   loadDeprecated[IdentityPayload],
			failures: []brokenRule{
				{"beneficiary.beneficiaryPerson[0].naturalPerson.geographicAddress[0].country", RulePattern},
				{"originatingVASP.originatingVASP.legalPerson.nationalIdentification.countryOfIssue", RuleC9},
				{"originatingVASP.originatingVASP.legalPerson.nationalIdentification.nationalIdentifier", RuleC11},
				{"originatingVASP.originatingVASP.legalPerson.nationalIdentification.registrationAuthority", RuleC9},
				{"beneficiaryVASP.beneficiaryVASP.legalPerson.nationalIdentification.countryOfIssue", RuleC9},
				{"beneficiaryVASP.beneficiaryVASP.legalPerson.nationalIdentification.nationalIdentifier", RuleC11},
				{"beneficiaryVASP.beneficiaryVASP.legalPerson.nationalIdentification.registrationAuthority", RuleC9},
			},
			definition: "#/",
			schema:     true,
		},
	}

	var tested []string
	for _, fixture := range fixtures {
		tested = append(tested, fixture.name)

		t.Run(fixture.name, func(t *testing.T) {
			value, err := fixture.load(readFixture(t, "trisa", "deprecations", fixture.name))
			if fixture.loadErr != nil {
				require.ErrorIs(t, err, fixture.loadErr, "it should not load: %s", fixture.reason)
			} else {
				require.NoError(t, err, "the fixture should load")

				errs, ok := errors.AsType[ValidationErrors](value.Validate())
				require.True(t, ok, "it should be invalid: %s", fixture.reason)

				var got []brokenRule
				for _, e := range errs {
					got = append(got, brokenRule{e.Path, e.Rule})
				}
				require.ElementsMatch(t, fixture.failures, got, "it should fail only because %s", fixture.reason)

				schemaErr := validateSchema(t, fixture.definition, value)
				require.Equal(t, fixture.schema, schemaErr != nil, "unexpected schema result: %v", schemaErr)
			}

			fixed, err := fixture.load(readFixture(t, "trisa", fixture.fixed))
			require.NoError(t, err, "the fixed fixture should load")
			require.NoError(t, fixed.Validate(), "the fixed fixture should be valid")
		})
	}

	t.Run("every fixture is tested", func(t *testing.T) {
		paths, err := filepath.Glob(filepath.Join("testdata", "trisa", "deprecations", "*.json"))
		require.NoError(t, err, "the glob should be a valid pattern")

		var names []string
		for _, path := range paths {
			names = append(names, filepath.Base(path))
		}
		slices.Sort(tested)
		require.Equal(t, tested, names, "each deprecated fixture needs a reason")
	})
}

// TestFixedTrisaFragments checks the fixtures in testdata/trisa that are not
// payloads against [IdentityPayload.Validate] and the schema.
func TestFixedTrisaFragments(t *testing.T) {
	fixtures := map[string]struct {
		definition string
		load       func([]byte) (Validator, error)
	}{
		"address.json":                 {"address", loadDeprecated[Address]},
		"legal_person.json":            {"legalPerson", loadDeprecated[LegalPerson]},
		"natural_person.json":          {"naturalPerson", loadDeprecated[NaturalPerson]},
		"person_legal_person.json":     {"person", loadDeprecated[Person]},
		"person_natural_person.json":   {"person", loadDeprecated[Person]},
		"national_identification.json": {"nationalIdentification", loadNationalIdentification},
	}

	for name, fixture := range fixtures {
		t.Run(name, func(t *testing.T) {
			value, err := fixture.load(readFixture(t, "trisa", name))
			require.NoError(t, err, "the fixture should load")
			require.NoError(t, value.Validate(), "the fixture should meet every constraint")
			require.NoError(t, validateSchema(t, fixture.definition, value), "the fixture should pass the schema")
		})
	}
}
