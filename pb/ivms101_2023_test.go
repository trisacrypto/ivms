package pb

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestIVMS1012023Fields checks that the fields added for IVMS 101.2023 survive a
// round trip through the binary and protojson encodings.
func TestIVMS1012023Fields(t *testing.T) {
	tests := []struct {
		name    string
		message proto.Message
		check   func(*testing.T, proto.Message)
	}{
		{
			name: "payload version 101.2023",
			message: &IdentityPayload{
				PayloadMetadata: &PayloadMetadata{
					PayloadVersion: PayloadVersionCode_PAYLOAD_VERSION_CODE_101_2023,
				},
			},
			check: func(t *testing.T, m proto.Message) {
				got := m.(*IdentityPayload).GetPayloadMetadata().GetPayloadVersion()
				require.Equal(t, PayloadVersionCode_PAYLOAD_VERSION_CODE_101_2023, got, "payload version should decode as 101.2023")
			},
		},
		{
			name: "person account numbers",
			message: &IdentityPayload{
				Originator: &Originator{
					OriginatorPersons: []*Person{{
						AccountNumbers: []string{"acct-1", "acct-2"},
						Person: &Person_LegalPerson{LegalPerson: &LegalPerson{
							CustomerIdentification: "customer-1",
						}},
					}},
				},
			},
			check: func(t *testing.T, m proto.Message) {
				person := m.(*IdentityPayload).GetOriginator().GetOriginatorPersons()[0]
				require.Equal(t, []string{"acct-1", "acct-2"}, person.GetAccountNumbers(), "account numbers should decode on the person")
			},
		},
		{
			name: "legal person customer identification",
			message: &IdentityPayload{
				OriginatingVasp: &OriginatingVasp{
					OriginatingVasp: &Person{Person: &Person_LegalPerson{LegalPerson: &LegalPerson{
						CustomerIdentification: "customer-2",
					}}},
				},
			},
			check: func(t *testing.T, m proto.Message) {
				legal := m.(*IdentityPayload).GetOriginatingVasp().GetOriginatingVasp().GetLegalPerson()
				require.Equal(t, "customer-2", legal.GetCustomerIdentification(), "customer identification should decode from field 6")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			binary, err := proto.Marshal(tc.message)
			require.NoError(t, err, "marshaling %s to binary should succeed", tc.name)
			fromBinary := &IdentityPayload{}
			require.NoError(t, proto.Unmarshal(binary, fromBinary), "unmarshaling %s from binary should succeed", tc.name)
			tc.check(t, fromBinary)

			text, err := protojson.Marshal(tc.message)
			require.NoError(t, err, "marshaling %s to protojson should succeed", tc.name)
			fromJSON := &IdentityPayload{}
			require.NoError(t, protojson.Unmarshal(text, fromJSON), "unmarshaling %s from protojson should succeed", tc.name)
			tc.check(t, fromJSON)
		})
	}
}

// TestPayloadVersionDefaultsToUnspecified checks that a payload written before
// payloadVersion existed decodes to the unspecified version rather than failing.
func TestPayloadVersionDefaultsToUnspecified(t *testing.T) {
	legacy := &PayloadMetadata{TransliterationMethod: []TransliterationMethodCode{
		TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_ARAB,
	}}
	data, err := proto.Marshal(legacy)
	require.NoError(t, err, "marshaling a payload without payloadVersion should succeed")

	decoded := &PayloadMetadata{}
	require.NoError(t, proto.Unmarshal(data, decoded), "unmarshaling a payload without payloadVersion should succeed")
	require.Equal(t, PayloadVersionCode_PAYLOAD_VERSION_CODE_UNSPECIFIED, decoded.GetPayloadVersion(), "a missing payloadVersion should decode as unspecified")
}

// TestFieldNumbersAreStable checks the field numbers that TRISA nodes already rely
// on, so that the protos only ever change additively.
func TestFieldNumbersAreStable(t *testing.T) {
	tests := []struct {
		name    string
		message proto.Message
		number  protoreflect.FieldNumber
		field   string
	}{
		{"person natural person", &Person{}, 1, "natural_person"},
		{"person legal person", &Person{}, 2, "legal_person"},
		{"person account numbers", &Person{}, 3, "account_numbers"},
		{"legal person customer number", &LegalPerson{}, 3, "customer_number"},
		{"legal person national identification", &LegalPerson{}, 4, "national_identification"},
		{"legal person customer identification", &LegalPerson{}, 6, "customer_identification"},
		{"intermediary vasp sequence", &IntermediaryVasp{}, 2, "sequence"},
		{"payload metadata transliteration method", &PayloadMetadata{}, 1, "transliteration_method"},
		{"payload metadata payload version", &PayloadMetadata{}, 2, "payload_version"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fields := tc.message.ProtoReflect().Descriptor().Fields()
			field := fields.ByNumber(tc.number)
			require.NotNil(t, field, "field number %d should exist", tc.number)
			require.Equal(t, protoreflect.Name(tc.field), field.Name(), "field number %d should keep its name", tc.number)
		})
	}
}
