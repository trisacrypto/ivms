package ivms

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestExamplesRoundTrip decodes each schema example and checks that encoding it
// again gives the same message, and that the result passes the schema.
func TestExamplesRoundTrip(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "examples", "*.json"))
	require.NoError(t, err, "examples glob should be a valid pattern")

	tested := 0
	for _, path := range paths {
		// This example is not a valid IVMS 101.2023 message, as testdata/README.md
		// explains, so it cannot be represented by these types.
		if filepath.Base(path) == "ivmsvalidator.json" {
			continue
		}
		tested++

		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			require.NoError(t, err, "the example should be readable")

			var payload IdentityPayload
			require.NoError(t, json.Unmarshal(data, &payload), "the example should decode")

			encoded, err := json.Marshal(payload)
			require.NoError(t, err, "the payload should encode")
			require.JSONEq(t, string(data), string(encoded), "encoding should preserve the message")
			require.NoError(t, validateSchema(t, "#/", payload), "the payload should pass the schema")
		})
	}

	require.NotZero(t, tested, "at least one example should be tested")
}

// TestPayloadSchema checks whole payloads built from the types against the full
// schema.
func TestPayloadSchema(t *testing.T) {
	t.Run("every field", func(t *testing.T) {
		require.NoError(t, validateSchema(t, "#/", fullIdentityPayload()), "a full payload should be valid")
	})

	t.Run("both kinds of person", func(t *testing.T) {
		legal := fullLegalPerson()
		payload := fullIdentityPayload()
		payload.Originator.OriginatorPersons = append(payload.Originator.OriginatorPersons, Person{LegalPerson: &legal})
		payload.Beneficiary.BeneficiaryPersons = append(payload.Beneficiary.BeneficiaryPersons, Person{LegalPerson: &legal})

		require.NoError(t, validateSchema(t, "#/", payload), "legal persons should be valid parties")
	})

	t.Run("required parts only", func(t *testing.T) {
		person := Person{NaturalPerson: &NaturalPerson{
			Name: NaturalPersonName{
				NameIdentifiers: []NaturalPersonNameID{{
					PrimaryIdentifier:  "Smith",
					NameIdentifierType: NaturalPersonNameLegal,
				}},
			},
			CustomerIdentification: "1002390",
		}}
		payload := IdentityPayload{
			Originator:      Originator{OriginatorPersons: []Person{person}},
			Beneficiary:     Beneficiary{BeneficiaryPersons: []Person{person}},
			PayloadMetadata: PayloadMetadata{PayloadVersion: PayloadVersion101_2023},
		}

		require.NoError(t, validateSchema(t, "#/", payload), "a minimal payload should be valid")
	})

	t.Run("empty", func(t *testing.T) {
		require.Error(t, validateSchema(t, "#/", IdentityPayload{}), "an empty payload should be invalid")
	})
}
