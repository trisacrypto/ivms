package pb

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// TestRoundTrip checks that an identity payload survives a trip through the
// binary and protojson encodings, so that the generated code is usable from Go.
func TestRoundTrip(t *testing.T) {
	payload := &IdentityPayload{
		Originator: &Originator{
			OriginatorPersons: []*Person{
				{Person: &Person_NaturalPerson{NaturalPerson: &NaturalPerson{
					CustomerIdentification: "customer-1",
					CountryOfResidence:     "US",
				}}},
			},
			AccountNumbers: []string{"acct-1"},
		},
		PayloadMetadata: &PayloadMetadata{
			TransliterationMethod: []TransliterationMethodCode{
				TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_ARAB,
			},
		},
	}

	tests := []struct {
		name      string
		marshal   func(proto.Message) ([]byte, error)
		unmarshal func([]byte, proto.Message) error
	}{
		{
			name:      "binary",
			marshal:   func(m proto.Message) ([]byte, error) { return proto.Marshal(m) },
			unmarshal: func(b []byte, m proto.Message) error { return proto.Unmarshal(b, m) },
		},
		{
			name:      "protojson",
			marshal:   func(m proto.Message) ([]byte, error) { return protojson.Marshal(m) },
			unmarshal: func(b []byte, m proto.Message) error { return protojson.Unmarshal(b, m) },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.marshal(payload)
			require.NoError(t, err, "marshaling the payload with %s should succeed", tc.name)

			decoded := &IdentityPayload{}
			require.NoError(t, tc.unmarshal(data, decoded), "unmarshaling the %s payload should succeed", tc.name)
			require.True(t, proto.Equal(payload, decoded), "the %s round trip should preserve every field", tc.name)
		})
	}
}
