package ivms

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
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

func TestIdentityPayloadProto(t *testing.T) {
	native := fullIdentityPayload()
	msg := &pb.IdentityPayload{
		Originator:      must(native.Originator.Proto()),
		Beneficiary:     must(native.Beneficiary.Proto()),
		OriginatingVasp: must(native.OriginatingVASP.Proto()),
		BeneficiaryVasp: must(native.BeneficiaryVASP.Proto()),
		TransferPath:    must(native.TransferPath.Proto()),
		PayloadMetadata: must(native.PayloadMetadata.Proto()),
	}

	testConversion(t, native, msg)

	t.Run("empty", func(t *testing.T) {
		got, err := IdentityPayload{}.Proto()
		require.NoError(t, err, "an empty payload should convert")
		require.Equal(t, &pb.IdentityPayload{}, got, "no field should be set")
	})

	t.Run("empty message", func(t *testing.T) {
		var got IdentityPayload
		require.NoError(t, got.FromProto(&pb.IdentityPayload{}), "an empty message should convert")

		want := IdentityPayload{PayloadMetadata: PayloadMetadata{PayloadVersion: PayloadVersion101}}
		require.Equal(t, want, got, "only the default version should be set")
	})

	t.Run("empty VASPs", func(t *testing.T) {
		var got IdentityPayload
		require.NoError(t, got.FromProto(&pb.IdentityPayload{
			OriginatingVasp: &pb.OriginatingVasp{},
			BeneficiaryVasp: &pb.BeneficiaryVasp{BeneficiaryVasp: &pb.Person{}},
		}), "empty VASPs should convert")
		require.Nil(t, got.OriginatingVASP, "a VASP with no person should be nil")
		require.Nil(t, got.BeneficiaryVASP, "a VASP with an empty person should be nil")

		payload := native
		payload.OriginatingVASP, payload.BeneficiaryVASP = &OriginatingVASP{}, &BeneficiaryVASP{}
		encoded, err := payload.Proto()
		require.NoError(t, err, "empty VASPs should convert")
		require.Nil(t, encoded.OriginatingVasp, "an empty VASP should be unset")
		require.Nil(t, encoded.BeneficiaryVasp, "an empty VASP should be unset")
	})

	t.Run("missing version", func(t *testing.T) {
		payload := native
		payload.PayloadMetadata = PayloadMetadata{}
		_, err := payload.Proto()
		require.ErrorIs(t, err, ErrUnknownCode, "the version is required")
		require.ErrorContains(t, err, "payloadMetadata: payloadVersion:", "the error should locate the field")
	})

	t.Run("errors", func(t *testing.T) {
		got := native
		err := got.FromProto(&pb.IdentityPayload{TransferPath: &pb.TransferPath{
			TransferPath: []*pb.IntermediaryVasp{{Sequence: math.MaxUint64}},
		}})
		require.ErrorIs(t, err, ErrInvalidSequence, "a sequence too large for an int64 should be rejected")
		require.ErrorContains(t, err, "transferPath: transferPath[0]: sequence:", "the error should locate the field")
		require.Equal(t, native, got, "the payload should be unchanged on an error")
	})
}

// testAccountNumbers checks how the account numbers of a party are read.
func testAccountNumbers(t *testing.T, read func(persons []*pb.Person, numbers []string) ([]Person, error)) {
	t.Helper()

	person := func(numbers ...string) *pb.Person {
		return &pb.Person{AccountNumbers: numbers}
	}

	testCases := []struct {
		name    string
		persons []*pb.Person
		numbers []string
		want    [][]string
	}{
		{
			name:    "moved to the first person",
			persons: []*pb.Person{person(), person()},
			numbers: []string{"a", "b"},
			want:    [][]string{{"a", "b"}, nil},
		},
		{
			name:    "added after its own",
			persons: []*pb.Person{person("a")},
			numbers: []string{"b"},
			want:    [][]string{{"a", "b"}},
		},
		{
			name:    "repeats skipped",
			persons: []*pb.Person{person("a"), person("b")},
			numbers: []string{"a", "b", "c", "c"},
			want:    [][]string{{"a", "c"}, {"b"}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			persons, err := read(tc.persons, tc.numbers)
			require.NoError(t, err, "the party should convert")

			got := make([][]string, len(persons))
			for i, p := range persons {
				got[i] = p.AccountNumbers
			}
			require.Equal(t, tc.want, got, "each number should be on one person")
		})
	}

	t.Run("no person", func(t *testing.T) {
		_, err := read(nil, []string{"a"})
		require.ErrorIs(t, err, ErrNoPerson, "the numbers should not be dropped")
	})
}

func TestOriginatorProto(t *testing.T) {
	native := fullIdentityPayload().Originator
	msg := &pb.Originator{OriginatorPersons: []*pb.Person{must(native.OriginatorPersons[0].Proto())}}

	testConversion(t, native, msg)

	t.Run("account numbers", func(t *testing.T) {
		testAccountNumbers(t, func(persons []*pb.Person, numbers []string) ([]Person, error) {
			var got Originator
			err := got.FromProto(&pb.Originator{OriginatorPersons: persons, AccountNumbers: numbers})
			return got.OriginatorPersons, err
		})
	})
}

func TestBeneficiaryProto(t *testing.T) {
	native := fullIdentityPayload().Beneficiary
	msg := &pb.Beneficiary{BeneficiaryPersons: []*pb.Person{must(native.BeneficiaryPersons[0].Proto())}}

	testConversion(t, native, msg)

	t.Run("account numbers", func(t *testing.T) {
		testAccountNumbers(t, func(persons []*pb.Person, numbers []string) ([]Person, error) {
			var got Beneficiary
			err := got.FromProto(&pb.Beneficiary{BeneficiaryPersons: persons, AccountNumbers: numbers})
			return got.BeneficiaryPersons, err
		})
	})
}

func TestOriginatingVASPProto(t *testing.T) {
	native := *fullIdentityPayload().OriginatingVASP
	testConversion(t, native, &pb.OriginatingVasp{OriginatingVasp: must(native.OriginatingVASP.Proto())})
}

func TestBeneficiaryVASPProto(t *testing.T) {
	native := *fullIdentityPayload().BeneficiaryVASP
	testConversion(t, native, &pb.BeneficiaryVasp{BeneficiaryVasp: must(native.BeneficiaryVASP.Proto())})
}

func TestIntermediaryVASPProto(t *testing.T) {
	native := fullIdentityPayload().TransferPath.TransferPath[1]
	testConversion(t, native, &pb.IntermediaryVasp{
		IntermediaryVasp: must(native.IntermediaryVASP.Proto()),
		Sequence:         1,
	})

	t.Run("negative sequence", func(t *testing.T) {
		_, err := IntermediaryVASP{Sequence: -1}.Proto()
		require.ErrorIs(t, err, ErrInvalidSequence, "the message cannot hold a negative sequence")
	})
}

func TestTransferPathProto(t *testing.T) {
	native := *fullIdentityPayload().TransferPath
	testConversion(t, native, &pb.TransferPath{TransferPath: []*pb.IntermediaryVasp{
		must(native.TransferPath[0].Proto()),
		must(native.TransferPath[1].Proto()),
	}})
}

func TestPayloadMetadataProto(t *testing.T) {
	native := PayloadMetadata{TransliterationMethod: TransliterationHan, PayloadVersion: PayloadVersion101_2023}
	testConversion(t, native, &pb.PayloadMetadata{
		TransliterationMethod: []pb.TransliterationMethodCode{pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_HANI},
		PayloadVersion:        pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_101_2023,
	})

	t.Run("unspecified version", func(t *testing.T) {
		var got PayloadMetadata
		require.NoError(t, got.FromProto(&pb.PayloadMetadata{}), "an empty message should convert")
		require.Equal(t, PayloadMetadata{PayloadVersion: PayloadVersion101}, got, "the version should be 101")
	})

	t.Run("errors", func(t *testing.T) {
		_, err := PayloadMetadata{}.Proto()
		require.ErrorIs(t, err, ErrUnknownCode, "the version is required")

		testCases := []struct {
			name string
			msg  *pb.PayloadMetadata
			want error
		}{
			{
				name: "two methods",
				msg:  &pb.PayloadMetadata{TransliterationMethod: []pb.TransliterationMethodCode{1, 2}},
				want: ErrConflictingValues,
			},
			{
				name: "unknown method",
				msg:  &pb.PayloadMetadata{TransliterationMethod: []pb.TransliterationMethodCode{99}},
				want: ErrUnknownCode,
			},
			{
				name: "unknown version",
				msg:  &pb.PayloadMetadata{PayloadVersion: 99},
				want: ErrUnknownCode,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				got := native
				require.ErrorIs(t, got.FromProto(tc.msg), tc.want, "the message should be rejected")
				require.Equal(t, native, got, "the metadata should be unchanged on an error")
			})
		}
	})
}
