package pb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// TestTrisaFixtures checks that payloads written by TRISA's current ivms101
// types decode into the generated types, both from protojson and from the binary
// encoding, and that the two decodings agree. The deprecated fixtures are not
// valid IVMS 101.2023, but a TRISA node can still send them.
func TestTrisaFixtures(t *testing.T) {
	for name, dir := range map[string]string{"current": "../testdata/trisa", "deprecated": "../testdata/trisa/deprecations"} {
		t.Run(name, func(t *testing.T) {
			jsonData, err := os.ReadFile(filepath.Join(dir, "identity_payload.pb.json"))
			require.NoError(t, err, "the TRISA protojson fixture should be readable")

			binaryData, err := os.ReadFile(filepath.Join(dir, "identity_payload.bin"))
			require.NoError(t, err, "the TRISA binary fixture should be readable")

			fromJSON := &IdentityPayload{}
			require.NoError(t, protojson.Unmarshal(jsonData, fromJSON), "the TRISA protojson fixture should decode into the new types")

			fromBinary := &IdentityPayload{}
			require.NoError(t, proto.Unmarshal(binaryData, fromBinary), "the TRISA binary fixture should decode into the new types")

			require.True(t, proto.Equal(fromJSON, fromBinary), "the protojson and binary fixtures should decode to the same payload")

			persons := fromBinary.GetOriginator().GetOriginatorPersons()
			require.NotEmpty(t, persons, "the fixture should contain an originator person")
			identifiers := persons[0].GetNaturalPerson().GetName().GetNameIdentifiers()
			require.NotEmpty(t, identifiers, "the fixture's originator should have a name identifier")
			require.Equal(t, "Howard", identifiers[0].GetPrimaryIdentifier(), "the fixture's first primary identifier should decode unchanged")
		})
	}
}
