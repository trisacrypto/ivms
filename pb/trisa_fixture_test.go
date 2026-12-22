package pb

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// TestTrisaFixtures checks that payloads written by TRISA's current ivms101
// types decode into the generated types, both from protojson and from the binary
// encoding, and that the two decodings agree.
func TestTrisaFixtures(t *testing.T) {
	jsonData, err := os.ReadFile("../testdata/trisa/identity_payload.pb.json")
	require.NoError(t, err, "the TRISA protojson fixture should be readable")

	binaryData, err := os.ReadFile("../testdata/trisa/identity_payload.bin")
	require.NoError(t, err, "the TRISA binary fixture should be readable")

	fromJSON := &IdentityPayload{}
	require.NoError(t, protojson.Unmarshal(jsonData, fromJSON), "the TRISA protojson fixture should decode into the new types")

	fromBinary := &IdentityPayload{}
	require.NoError(t, proto.Unmarshal(binaryData, fromBinary), "the TRISA binary fixture should decode into the new types")

	require.True(t, proto.Equal(fromJSON, fromBinary), "the protojson and binary fixtures should decode to the same payload")

	persons := fromBinary.GetOriginator().GetOriginatorPersons()
	require.NotEmpty(t, persons, "the fixture should contain an originator person")
	name := persons[0].GetNaturalPerson().GetName().GetNameIdentifiers()
	require.NotEmpty(t, name, "the fixture's originator should have a name identifier")
	require.Equal(t, "Howard", name[0].GetPrimaryIdentifier(), "the fixture's first primary identifier should decode unchanged")
}
