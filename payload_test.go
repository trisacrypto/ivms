package ivms

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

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

// TestTrisaPayloadProto converts the payload written by TRISA's own types, which
// differs from what this package writes in ways an older node would send.
func TestTrisaPayloadProto(t *testing.T) {
	jsonData, err := os.ReadFile(filepath.Join("testdata", "trisa", "identity_payload.pb.json"))
	require.NoError(t, err, "the protojson fixture should be readable")
	fromJSON := &pb.IdentityPayload{}
	require.NoError(t, protojson.Unmarshal(jsonData, fromJSON), "the protojson fixture should decode")

	binaryData, err := os.ReadFile(filepath.Join("testdata", "trisa", "identity_payload.bin"))
	require.NoError(t, err, "the binary fixture should be readable")
	fromBinary := &pb.IdentityPayload{}
	require.NoError(t, proto.Unmarshal(binaryData, fromBinary), "the binary fixture should decode")

	for name, fixture := range map[string]*pb.IdentityPayload{"protojson": fromJSON, "binary": fromBinary} {
		t.Run(name, func(t *testing.T) {
			var payload IdentityPayload
			require.NoError(t, payload.FromProto(fixture), "the fixture should convert")

			got, err := payload.Proto()
			require.NoError(t, err, "the payload should convert back")

			// The fixture has its account numbers on the parties and no payload
			// version. Both are written where IVMS 101.2023 has them.
			want := proto.Clone(fixture).(*pb.IdentityPayload)
			require.NotEmpty(t, want.Originator.AccountNumbers, "the fixture should have originator account numbers")
			want.Originator.OriginatorPersons[0].AccountNumbers = want.Originator.AccountNumbers
			want.Originator.AccountNumbers = nil
			require.NotEmpty(t, want.Beneficiary.AccountNumbers, "the fixture should have beneficiary account numbers")
			want.Beneficiary.BeneficiaryPersons[0].AccountNumbers = want.Beneficiary.AccountNumbers
			want.Beneficiary.AccountNumbers = nil
			want.PayloadMetadata.PayloadVersion = pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_101

			require.True(t, proto.Equal(want, got), "expected %v, got %v", want, got)
			require.NoError(t, validateSchema(t, "#/", payload), "the payload should pass the schema")
			require.NoError(t, payload.Validate(), "the payload should meet every constraint")
		})
	}
}
