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

// TestPayloadMsgPackRoundTrip sends payloads through MsgPack and checks that
// nothing is lost, so that the JSON of the result matches the original.
func TestPayloadMsgPackRoundTrip(t *testing.T) {
	// The examples have no dates, so a payload with every field set is added.
	full, err := json.Marshal(fullIdentityPayload())
	require.NoError(t, err, "the full payload should marshal")
	messages := map[string][]byte{"every field": full}

	for _, name := range []string{"business_example_001.json", "business_example_002.json"} {
		data, err := os.ReadFile(filepath.Join("testdata", "examples", name))
		require.NoError(t, err, "the example should be readable")
		messages[name] = data
	}

	for name, message := range messages {
		t.Run(name, func(t *testing.T) {
			var payload IdentityPayload
			require.NoError(t, json.Unmarshal(message, &payload), "the message should decode")

			packed, err := payload.MarshalMsg(nil)
			require.NoError(t, err, "the payload should marshal as MsgPack")

			var unpacked IdentityPayload
			_, err = unpacked.UnmarshalMsg(packed)
			require.NoError(t, err, "the MsgPack should unmarshal")
			require.Equal(t, payload, unpacked, "MsgPack should preserve the payload")

			encoded, err := json.Marshal(unpacked)
			require.NoError(t, err, "the payload should encode as JSON")
			require.JSONEq(t, string(message), string(encoded), "the JSON should match the original")
		})
	}
}
