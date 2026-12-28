package ivms

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// fullIdentityPayload returns a payload with every field set.
func fullIdentityPayload() IdentityPayload {
	natural, legal := fullNaturalPerson(), fullLegalPerson()
	person := Person{NaturalPerson: &natural, AccountNumbers: []string{"10023909"}}
	vasp := Person{LegalPerson: &legal}

	return IdentityPayload{
		Originator:      Originator{OriginatorPersons: []Person{person}},
		Beneficiary:     Beneficiary{BeneficiaryPersons: []Person{person}},
		OriginatingVASP: &OriginatingVASP{OriginatingVASP: vasp},
		BeneficiaryVASP: &BeneficiaryVASP{BeneficiaryVASP: vasp},
		TransferPath: &TransferPath{
			TransferPath: []IntermediaryVASP{
				{IntermediaryVASP: vasp, Sequence: 0},
				{IntermediaryVASP: vasp, Sequence: 1},
			},
		},
		PayloadMetadata: PayloadMetadata{
			TransliterationMethod: TransliterationHan,
			PayloadVersion:        PayloadVersion101_2023,
		},
	}
}

func TestIdentityPayload(t *testing.T) {
	testSchemaFields(t, "#/", fullIdentityPayload())
}

func TestOriginator(t *testing.T) {
	testSchemaFields(t, "#/properties/originator", fullIdentityPayload().Originator)
}

func TestBeneficiary(t *testing.T) {
	testSchemaFields(t, "#/properties/beneficiary", fullIdentityPayload().Beneficiary)
}

func TestOriginatingVASP(t *testing.T) {
	testWrappedPerson(t, "#/properties/originatingVASP", *fullIdentityPayload().OriginatingVASP)
}

func TestBeneficiaryVASP(t *testing.T) {
	testWrappedPerson(t, "#/properties/beneficiaryVASP", *fullIdentityPayload().BeneficiaryVASP)
}

func TestIntermediaryVASP(t *testing.T) {
	testWrappedPerson(t, "#/$defs/IntermediaryVASP", fullIdentityPayload().TransferPath.TransferPath[1])
}

// The schema allows any integer of up to 18 digits, including negative ones.
// Checking the order of a chain is left to validation.
func TestIntermediaryVASPSequence(t *testing.T) {
	for _, sequence := range []int64{-999999999999999999, -1, 999999999999999999} {
		value := fullIdentityPayload().TransferPath.TransferPath[0]
		value.Sequence = sequence

		require.NoError(t, validateSchema(t, "#/$defs/IntermediaryVASP", value), "sequence %d should pass the schema", sequence)

		data, err := json.Marshal(value)
		require.NoError(t, err, "sequence %d should marshal", sequence)

		var decoded IntermediaryVASP
		require.NoError(t, json.Unmarshal(data, &decoded), "sequence %d should decode", sequence)
		require.Equal(t, sequence, decoded.Sequence, "decoding should keep the sequence exactly")
	}
}

func TestTransferPath(t *testing.T) {
	testSchemaFields(t, "#/properties/transferPath", *fullIdentityPayload().TransferPath)
}

func TestPayloadMetadata(t *testing.T) {
	testSchemaFields(t, "#/properties/payloadMetadata", fullIdentityPayload().PayloadMetadata)
}

// testWrappedPerson is [testSchemaFields] for a type that always holds a person.
// Its empty value cannot be encoded, so omitted fields are not checked.
func testWrappedPerson[T any](t *testing.T, definition string, full T) {
	t.Helper()
	properties, required := schemaFields(t, definition)

	t.Run("field names", func(t *testing.T) {
		keys := jsonKeys(t, full)
		require.ElementsMatch(t, properties, keys, "a full value should encode exactly the schema properties")
		require.Subset(t, keys, required, "the required properties should be encoded")
	})

	t.Run("round trip", func(t *testing.T) {
		data, err := json.Marshal(full)
		require.NoError(t, err, "the full value should marshal")

		var decoded T
		require.NoError(t, json.Unmarshal(data, &decoded), "the full value should decode")
		require.Equal(t, full, decoded, "decoding should restore the value")
	})

	t.Run("no person", func(t *testing.T) {
		var empty T
		_, err := json.Marshal(empty)
		require.ErrorIs(t, err, ErrInvalidPerson, "a value without its person should not marshal")
	})
}
