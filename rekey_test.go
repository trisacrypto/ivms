package ivms

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
	"google.golang.org/protobuf/encoding/protojson"
)

// readFixture reads a file of the testdata directory.
func readFixture(t testing.TB, path ...string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(append([]string{"testdata"}, path...)...))
	require.NoError(t, err, "the fixture should be readable")
	return data
}

// loadLegacy loads JSON that is expected to be valid.
func loadLegacy[T legacyValue](t *testing.T, data []byte) T {
	t.Helper()

	var value T
	require.NoError(t, UnmarshalLegacyJSON(data, &value), "the legacy JSON should load")
	return value
}

// jsonStrings collects every string value in JSON, leaving out the keys.
func jsonStrings(t *testing.T, data []byte) []string {
	t.Helper()

	var tree any
	require.NoError(t, json.Unmarshal(data, &tree), "the JSON should parse")

	var strings []string
	var walk func(any)
	walk = func(value any) {
		switch value := value.(type) {
		case string:
			strings = append(strings, value)
		case []any:
			for _, item := range value {
				walk(item)
			}
		case map[string]any:
			for _, item := range value {
				walk(item)
			}
		}
	}
	walk(tree)
	return strings
}

// requireNothingLost checks that every value of the source is still in the
// loaded value, and that nothing but the given values was added.
func requireNothingLost(t *testing.T, source []byte, loaded any, added ...string) {
	t.Helper()

	encoded, err := json.Marshal(loaded)
	require.NoError(t, err, "the loaded value should encode")
	require.ElementsMatch(t, append(jsonStrings(t, source), added...), jsonStrings(t, encoded), "no value should be lost or changed")
}

func TestUnmarshalLegacyFixtures(t *testing.T) {
	t.Run("IdentityPayload", func(t *testing.T) {
		data := readFixture(t, "trisa", "identity_payload.json")
		payload := loadLegacy[IdentityPayload](t, data)
		requireNothingLost(t, data, payload, "101")

		originator := payload.Originator.OriginatorPersons
		require.Len(t, originator, 1, "the originator should not be lost")
		require.Equal(t, []string{"14HmBSwec8XrcWge9Zi1ZngNia64u3Wd2v"}, originator[0].AccountNumbers, "account numbers should move to the person")
		require.Equal(t, "38017", originator[0].NaturalPerson.GeographicAddresses[0].PostCode, "postCode should be read")
		require.Len(t, payload.Beneficiary.BeneficiaryPersons, 1, "the beneficiary should not be lost")
		require.NotNil(t, payload.OriginatingVASP, "the originating VASP should not be lost")
		require.NotNil(t, payload.BeneficiaryVASP, "the beneficiary VASP should not be lost")
		require.Equal(t, PayloadVersion101, payload.PayloadMetadata.PayloadVersion, "old payloads are IVMS 101")

		alternate := loadLegacy[IdentityPayload](t, readFixture(t, "trisa", "identity_payload_alt.json"))
		require.Equal(t, payload, alternate, "the other key names should load to the same payload")
	})

	t.Run("NaturalPerson", func(t *testing.T) {
		data := readFixture(t, "trisa", "natural_person.json")
		requireNothingLost(t, data, loadLegacy[NaturalPerson](t, data))
	})

	t.Run("LegalPerson", func(t *testing.T) {
		data := readFixture(t, "trisa", "legal_person.json")
		person := loadLegacy[LegalPerson](t, data)
		requireNothingLost(t, data, person)
		require.Equal(t, "abc1234", person.CustomerIdentification, "customerNumber should be read")
	})

	t.Run("Address", func(t *testing.T) {
		data := readFixture(t, "trisa", "address.json")
		requireNothingLost(t, data, loadLegacy[Address](t, data))
	})

	for _, name := range []string{"person_natural_person.json", "person_legal_person.json"} {
		t.Run(name, func(t *testing.T) {
			data := readFixture(t, "trisa", name)
			requireNothingLost(t, data, loadLegacy[Person](t, data))
		})
	}
}

func TestUnmarshalLegacyProtoJSON(t *testing.T) {
	// The loader reads protojson as converting the message would.
	fromProto := func(t *testing.T, msg *pb.IdentityPayload) IdentityPayload {
		t.Helper()

		var payload IdentityPayload
		require.NoError(t, payload.FromProto(msg), "the message should convert")
		return payload
	}

	fixture := readFixture(t, "trisa", "identity_payload.pb.json")
	msg := &pb.IdentityPayload{}
	require.NoError(t, protojson.Unmarshal(fixture, msg), "the fixture should be protojson")

	t.Run("Fixture", func(t *testing.T) {
		require.Equal(t, fromProto(t, msg), loadLegacy[IdentityPayload](t, fixture), "both should read the fixture alike")
	})

	// Add the parts that the fixture does not have.
	msg.TransferPath = &pb.TransferPath{TransferPath: []*pb.IntermediaryVasp{
		{IntermediaryVasp: msg.GetOriginatingVasp().GetOriginatingVasp(), Sequence: 0},
		{IntermediaryVasp: msg.GetBeneficiaryVasp().GetBeneficiaryVasp(), Sequence: 1},
	}}

	versions := []pb.PayloadVersionCode{
		pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_UNSPECIFIED,
		pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_101,
		pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_101_2023,
	}

	options := map[string]protojson.MarshalOptions{
		"default":     {},
		"proto names": {UseProtoNames: true},
		"unpopulated": {EmitUnpopulated: true},
		"both":        {UseProtoNames: true, EmitUnpopulated: true},
	}

	for name, marshaler := range options {
		for _, version := range versions {
			t.Run(name+"/"+version.String(), func(t *testing.T) {
				msg.PayloadMetadata = &pb.PayloadMetadata{
					TransliterationMethod: []pb.TransliterationMethodCode{pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_HANI},
					PayloadVersion:        version,
				}
				data, err := marshaler.Marshal(msg)
				require.NoError(t, err, "the message should encode")
				require.Equal(t, fromProto(t, msg), loadLegacy[IdentityPayload](t, data), "both should read the message alike")
			})
		}

		t.Run(name+"/empty", func(t *testing.T) {
			empty := &pb.IdentityPayload{}
			data, err := marshaler.Marshal(empty)
			require.NoError(t, err, "an empty message should encode")
			require.Equal(t, fromProto(t, empty), loadLegacy[IdentityPayload](t, data), "both should read an empty message alike")
		})
	}
}

func TestUnmarshalLegacySchemaJSON(t *testing.T) {
	// JSON in the form of the schema loads as json.Unmarshal reads it.
	for _, name := range []string{"business_example_001.json", "business_example_002.json"} {
		t.Run(name, func(t *testing.T) {
			data := readFixture(t, "examples", name)

			var expected IdentityPayload
			require.NoError(t, json.Unmarshal(data, &expected), "the example should decode")

			// The loader gives a payload without a version the first one.
			if expected.PayloadMetadata.PayloadVersion == "" {
				expected.PayloadMetadata.PayloadVersion = PayloadVersion101
			}
			require.Equal(t, expected, loadLegacy[IdentityPayload](t, data), "both decoders should agree")
		})
	}

	t.Run("UnsetValues", func(t *testing.T) {
		// Unset codes and dates are written as empty strings, and stay unset.
		natural := &NaturalPerson{
			Name:                   NaturalPersonName{NameIdentifiers: []NaturalPersonNameID{{PrimaryIdentifier: "Wu"}}},
			GeographicAddresses:    []Address{{}},
			NationalIdentification: &NationalIdentification{},
			DateAndPlaceOfBirth:    &DateAndPlaceOfBirth{},
		}
		expected := IdentityPayload{
			Originator: Originator{OriginatorPersons: []Person{natural.Person()}},
		}
		data, err := json.Marshal(expected)
		require.NoError(t, err, "an incomplete payload should encode")
		require.Equal(t, expected, loadLegacy[IdentityPayload](t, data), "unset values should not be filled in")
	})
}

func TestUnmarshalLegacyMissingTypes(t *testing.T) {
	// trisa left out a code that was the zero value of its enum.
	t.Run("NaturalPerson", func(t *testing.T) {
		person := loadLegacy[NaturalPerson](t, []byte(`{
			"name": {"nameIdentifier": [{"primaryIdentifier": "Wu"}]},
			"geographicAddress": [{"country": "US"}, {"addressType": "misc"}, {"addressType": "ADDRESS_TYPE_CODE_MISC"}],
			"nationalIdentification": {"nationalIdentifier": "1"}
		}`))
		require.Equal(t, NaturalPersonNameMisc, person.Name.NameIdentifiers[0].NameIdentifierType, "a missing name type is MISC")
		require.Equal(t, NationalIdentifierMisc, person.NationalIdentification.NationalIdentifierType, "a missing identifier type is MISC")
		for _, address := range person.GeographicAddresses {
			require.Equal(t, AddressTypeGeographic, address.AddressType, "a missing or MISC address type is GEOG")
		}
	})

	testCases := []struct {
		name     string
		types    []string
		expected []LegalPersonNameTypeCode
	}{
		{name: "missing", types: []string{""}, expected: []LegalPersonNameTypeCode{LegalPersonNameLegal}},
		{name: "explicit", types: []string{`"LEGAL_PERSON_NAME_TYPE_CODE_MISC"`}, expected: []LegalPersonNameTypeCode{LegalPersonNameLegal}},
		{name: "only the first is legal", types: []string{"", `"misc"`}, expected: []LegalPersonNameTypeCode{LegalPersonNameLegal, LegalPersonNameTrading}},
		{name: "has a legal name", types: []string{"", `"LEGL"`}, expected: []LegalPersonNameTypeCode{LegalPersonNameTrading, LegalPersonNameLegal}},
		{name: "other names", types: []string{`"SHRT"`, ""}, expected: []LegalPersonNameTypeCode{LegalPersonNameShort, LegalPersonNameLegal}},
	}

	for _, tc := range testCases {
		t.Run("LegalPerson/"+tc.name, func(t *testing.T) {
			var ids []map[string]any
			for _, kind := range tc.types {
				id := map[string]any{"legalPersonName": "Acme"}
				if kind != "" {
					id["legalPersonNameIdentifierType"] = json.RawMessage(kind)
				}
				ids = append(ids, id)
			}
			data, err := json.Marshal(map[string]any{"name": map[string]any{"nameIdentifier": ids, "localNameIdentifier": ids}})
			require.NoError(t, err, "the test case should encode")

			person := loadLegacy[LegalPerson](t, data)
			for i, expected := range tc.expected {
				require.Equal(t, expected, person.Name.NameIdentifiers[i].LegalPersonNameIdentifierType, "unexpected type of name %d", i)
				require.Equal(t, expected, person.Name.LocalNameIdentifiers[i].LegalPersonNameIdentifierType, "each list is resolved on its own")
			}
		})
	}
}

func TestUnmarshalLegacyRewrites(t *testing.T) {
	const natural = `{"naturalPerson": {}}`

	t.Run("CodeCase", func(t *testing.T) {
		address := loadLegacy[Address](t, []byte(`{"AddressType": "address_type_code_bizz", "PostCode": "02151"}`))
		require.Equal(t, Address{AddressType: AddressTypeBusiness, PostCode: "02151"}, address, "keys and codes may be in any case")
	})

	t.Run("RepeatedKeys", func(t *testing.T) {
		address := loadLegacy[Address](t, []byte(`{"addressType": "HOME", "city": "Boston", "townName": "", "town": "Boston"}`))
		require.Equal(t, "Boston", address.TownName, "empty and equal values are not a conflict")
	})

	t.Run("EmptyVASPs", func(t *testing.T) {
		payload := loadLegacy[IdentityPayload](t, []byte(`{
			"originator": {},
			"originatingVASP": {},
			"beneficiaryVASP": {"beneficiaryVASP": {}},
			"transferPath": {"transferPath": [{"intermediaryVASP": {}, "sequence": 1}]},
			"payloadMetadata": {}
		}`))
		require.Nil(t, payload.OriginatingVASP, "an empty originating VASP is left nil")
		require.Nil(t, payload.BeneficiaryVASP, "an empty beneficiary VASP is left nil")
		require.Equal(t, []IntermediaryVASP{{Sequence: 1}}, payload.TransferPath.TransferPath, "an empty intermediary keeps its place")
		require.Equal(t, PayloadVersion101, payload.PayloadMetadata.PayloadVersion, "empty metadata gets the default version")
	})

	t.Run("AccountNumbers", func(t *testing.T) {
		payload := loadLegacy[IdentityPayload](t, []byte(`{"beneficiaries": {
			"beneficiary": [{"naturalPerson": {}, "accountNumber": ["a"]}, `+natural+`],
			"account_numbers": ["a", "b"]
		}}`))
		persons := payload.Beneficiary.BeneficiaryPersons
		require.Equal(t, []string{"a", "b"}, persons[0].AccountNumbers, "new numbers move to the first person")
		require.Empty(t, persons[1].AccountNumbers, "other persons are not given numbers")
	})

	methods := []struct {
		name     string
		metadata string
		expected TransliterationMethodCode
	}{
		{name: "list", metadata: `{"transliterationMethod": ["HANI"]}`, expected: TransliterationHan},
		{name: "other", metadata: `{"methods": ["OTHR"]}`, expected: TransliterationOther},
		{name: "string", metadata: `{"transliterationMethod": "hani"}`, expected: TransliterationHan},
		{name: "empty list", metadata: `{"transliterationMethod": []}`},
		{name: "empty string", metadata: `{"transliterationMethod": ""}`},
	}

	for _, tc := range methods {
		t.Run("Transliteration/"+tc.name, func(t *testing.T) {
			payload := loadLegacy[IdentityPayload](t, []byte(`{"payloadMetadata": `+tc.metadata+`}`))
			require.Equal(t, tc.expected, payload.PayloadMetadata.TransliterationMethod, "unexpected method")
		})
	}

	t.Run("LargeSequence", func(t *testing.T) {
		payload := loadLegacy[IdentityPayload](t, []byte(`{"transfer_path": {"transfer_path": [{"sequence": 999999999999999999}]}}`))
		require.EqualValues(t, 999999999999999999, payload.TransferPath.TransferPath[0].Sequence, "a number should not be rounded")
	})
}

func TestUnmarshalLegacyErrors(t *testing.T) {
	testCases := []struct {
		name string
		data string
		err  error
	}{
		{name: "conflicting keys", data: `{"originator": {"accountNumber": ["b"]}, "originators": {"accountNumber": ["a"]}}`, err: ErrConflictingValues},
		{name: "two methods", data: `{"payloadMetadata": {"transliterationMethod": ["HANI", "ARAB"]}}`, err: ErrConflictingValues},
		{name: "unknown method", data: `{"payloadMetadata": {"transliterationMethod": ["nope"]}}`, err: ErrUnknownCode},
		{name: "unknown payload version", data: `{"payloadMetadata": {"payloadVersion": "PAYLOAD_VERSION_CODE_9"}}`, err: ErrUnknownCode},
		{name: "unknown code", data: `{"originator": {"originatorPersons": [{"naturalPerson": {"geographicAddress": [{"addressType": "nope"}]}}]}}`, err: ErrUnknownCode},
		{name: "account numbers without a person", data: `{"originator": {"accountNumber": ["a"]}}`, err: ErrNoPerson},
		{name: "two kinds of person", data: `{"originatingVASP": {"originatingVASP": {"naturalPerson": {}, "legalPerson": {}}}}`, err: ErrInvalidPerson},
		{name: "bad date", data: `{"originator": {"originatorPersons": [{"naturalPerson": {"dob": {"dob": "10/04/1992"}}}]}}`, err: ErrInvalidDate},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			payload := IdentityPayload{PayloadMetadata: PayloadMetadata{PayloadVersion: PayloadVersion101_2023}}
			before := payload
			err := UnmarshalLegacyJSON([]byte(tc.data), &payload)
			require.ErrorIs(t, err, tc.err, "the data should be rejected")
			require.Equal(t, before, payload, "a failed load should not change the value")
		})
	}

	for _, data := range []string{"", "{", `{} {}`, `[]`, `"text"`} {
		var address Address
		require.Error(t, UnmarshalLegacyJSON([]byte(data), &address), "%q is not an address", data)
	}

	var payload IdentityPayload
	sequence := []byte(`{"transferPath": {"transferPath": [{"sequence": "first"}]}}`)
	require.Error(t, UnmarshalLegacyJSON(sequence, &payload), "a sequence must be a number")

	address := Address{Country: "US"}
	require.NoError(t, UnmarshalLegacyJSON([]byte("null"), &address), "null is not an error")
	require.Equal(t, "US", address.Country, "null should leave the value unchanged")
}
