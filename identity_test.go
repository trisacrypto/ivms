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

// minimalPerson is a natural person with only what an originator needs.
func minimalPerson() Person {
	return Person{NaturalPerson: &NaturalPerson{
		Name: NaturalPersonName{
			NameIdentifiers: []NaturalPersonNameID{{PrimaryIdentifier: "Smith", NameIdentifierType: NaturalPersonNameLegal}},
		},
		CustomerIdentification: "1002390",
	}}
}

func TestIdentityPayloadValidate(t *testing.T) {
	valid := func() IdentityPayload {
		return IdentityPayload{
			Originator:      Originator{OriginatorPersons: []Person{minimalPerson()}},
			Beneficiary:     Beneficiary{BeneficiaryPersons: []Person{minimalPerson()}},
			PayloadMetadata: PayloadMetadata{PayloadVersion: PayloadVersion101_2023},
		}
	}

	cases := []validationCase[IdentityPayload]{
		{name: "required parts only"},
		{
			name:   "every field",
			change: func(p *IdentityPayload) { *p = fullIdentityPayload() },
		},
		{
			name:   "empty payload",
			change: func(p *IdentityPayload) { *p = IdentityPayload{} },
			failures: []failure{
				{"originator.originatorPerson", RuleMinItems},
				{"beneficiary.beneficiaryPerson", RuleMinItems},
				{"payloadMetadata.payloadVersion", RuleRequired},
			},
		},
		{
			name: "failures in every part",
			change: func(p *IdentityPayload) {
				p.Originator.OriginatorPersons[0].NaturalPerson.Name.NameIdentifiers[0].PrimaryIdentifier = ""
				p.Beneficiary.BeneficiaryPersons[0] = Person{}
				p.OriginatingVASP = &OriginatingVASP{}
				p.BeneficiaryVASP = &BeneficiaryVASP{}
				p.TransferPath = &TransferPath{TransferPath: []IntermediaryVASP{{IntermediaryVASP: minimalPerson()}, {Sequence: 1}}}
				p.PayloadMetadata.TransliterationMethod = "latn"
			},
			failures: []failure{
				{"originator.originatorPerson[0].naturalPerson.name.nameIdentifier[0].primaryIdentifier", RuleRequired},
				{"beneficiary.beneficiaryPerson[0]", RuleOneOf},
				{"originatingVASP.originatingVASP", RuleOneOf},
				{"beneficiaryVASP.beneficiaryVASP", RuleOneOf},
				{"transferPath.transferPath[1].intermediaryVASP", RuleOneOf},
				{"payloadMetadata.transliterationMethod", RuleCode},
			},
		},
		{
			name:   "empty transfer path",
			change: func(p *IdentityPayload) { p.TransferPath = &TransferPath{} },
		},
	}

	testValidate(t, "#/", valid, cases)
}

func TestOriginatorValidate(t *testing.T) {
	valid := func() Originator {
		return Originator{OriginatorPersons: []Person{minimalPerson()}}
	}
	// An originator with a name and nothing else to identify them.
	natural := func() Person {
		person := minimalPerson()
		person.NaturalPerson.CustomerIdentification = ""
		return person
	}
	legal := func() Person {
		return Person{LegalPerson: &LegalPerson{Name: LegalPersonName{
			NameIdentifiers: []LegalPersonNameID{{LegalPersonName: "ACME", LegalPersonNameIdentifierType: LegalPersonNameLegal}},
		}}}
	}
	address := Address{AddressType: AddressTypeGeographic, AddressLine: []string{"24 Potential Street"}, Country: "US"}
	identification := NationalIdentification{
		NationalIdentifierType: NationalIdentifierMisc,
		NationalIdentifier:     "446005",
		RegistrationAuthority:  "RA000553",
	}
	home := address
	home.AddressType = AddressTypeHome

	// use replaces the originator with a changed person.
	use := func(person func() Person, change func(*Person)) func(*Originator) {
		return func(o *Originator) {
			changed := person()
			change(&changed)
			o.OriginatorPersons = []Person{changed}
		}
	}

	cases := []validationCase[Originator]{
		{name: "natural person with a customer identification"},
		{
			name:   "natural person with an address",
			change: use(natural, func(p *Person) { p.NaturalPerson.GeographicAddresses = []Address{address} }),
		},
		{
			name:   "natural person with a national identification",
			change: use(natural, func(p *Person) { p.NaturalPerson.NationalIdentification = &identification }),
		},
		{
			name: "natural person with a date and place of birth",
			change: use(natural, func(p *Person) {
				p.NaturalPerson.DateAndPlaceOfBirth = &DateAndPlaceOfBirth{DateOfBirth: NewDate(1986, 6, 2), PlaceOfBirth: "Knoxville"}
			}),
		},
		{
			name:     "natural person with only a name",
			change:   use(natural, func(*Person) {}),
			failures: []failure{{"originatorPerson[0].naturalPerson", RuleC1}},
		},
		{
			name:   "legal person with an address",
			change: use(legal, func(p *Person) { p.LegalPerson.GeographicAddresses = []Address{address} }),
		},
		{
			name:     "legal person with only a home address",
			change:   use(legal, func(p *Person) { p.LegalPerson.GeographicAddresses = []Address{home} }),
			failures: []failure{{"originatorPerson[0].legalPerson", RuleC4}},
		},
		{
			name:   "legal person with a geographic address among others",
			change: use(legal, func(p *Person) { p.LegalPerson.GeographicAddresses = []Address{home, address} }),
		},
		{
			name: "legal person with a home address and a customer identification",
			change: use(legal, func(p *Person) {
				p.LegalPerson.GeographicAddresses = []Address{home}
				p.LegalPerson.CustomerIdentification = "1002390"
			}),
		},
		{
			name:   "legal person with a national identification",
			change: use(legal, func(p *Person) { p.LegalPerson.NationalIdentification = &identification }),
		},
		{
			name:   "legal person with a customer identification",
			change: use(legal, func(p *Person) { p.LegalPerson.CustomerIdentification = "1002390" }),
		},
		{
			name:     "legal person with only a name",
			change:   use(legal, func(*Person) {}),
			failures: []failure{{"originatorPerson[0].legalPerson", RuleC4}},
		},
		{
			name:     "no persons",
			change:   func(o *Originator) { o.OriginatorPersons = nil },
			failures: []failure{{"originatorPerson", RuleMinItems}},
		},
		{
			name:     "repeated person",
			change:   func(o *Originator) { o.OriginatorPersons = append(o.OriginatorPersons, minimalPerson()) },
			failures: []failure{{"originatorPerson[1]", RuleUniqueItems}},
		},
	}

	testValidate(t, "#/properties/originator", valid, cases)
}

func TestBeneficiaryValidate(t *testing.T) {
	valid := func() Beneficiary {
		return Beneficiary{BeneficiaryPersons: []Person{minimalPerson()}}
	}

	cases := []validationCase[Beneficiary]{
		{name: "valid"},
		{
			// C1 does not apply to a beneficiary.
			name:   "natural person with only a name",
			change: func(b *Beneficiary) { b.BeneficiaryPersons[0].NaturalPerson.CustomerIdentification = "" },
		},
		{
			name:     "no persons",
			change:   func(b *Beneficiary) { b.BeneficiaryPersons = nil },
			failures: []failure{{"beneficiaryPerson", RuleMinItems}},
		},
		{
			name:     "repeated person",
			change:   func(b *Beneficiary) { b.BeneficiaryPersons = append(b.BeneficiaryPersons, minimalPerson()) },
			failures: []failure{{"beneficiaryPerson[1]", RuleUniqueItems}},
		},
	}

	testValidate(t, "#/properties/beneficiary", valid, cases)
}

func TestOriginatingVASPValidate(t *testing.T) {
	valid := func() OriginatingVASP {
		return OriginatingVASP{OriginatingVASP: minimalPerson()}
	}

	cases := []validationCase[OriginatingVASP]{
		{name: "valid"},
		{
			name:     "no person",
			change:   func(v *OriginatingVASP) { v.OriginatingVASP = Person{} },
			failures: []failure{{"originatingVASP", RuleOneOf}},
		},
	}

	testValidate(t, "#/properties/originatingVASP", valid, cases)
}

func TestBeneficiaryVASPValidate(t *testing.T) {
	valid := func() BeneficiaryVASP {
		return BeneficiaryVASP{BeneficiaryVASP: minimalPerson()}
	}

	cases := []validationCase[BeneficiaryVASP]{
		{name: "valid"},
		{
			name:     "no person",
			change:   func(v *BeneficiaryVASP) { v.BeneficiaryVASP = Person{} },
			failures: []failure{{"beneficiaryVASP", RuleOneOf}},
		},
	}

	testValidate(t, "#/properties/beneficiaryVASP", valid, cases)
}

func TestIntermediaryVASPValidate(t *testing.T) {
	valid := func() IntermediaryVASP {
		return IntermediaryVASP{IntermediaryVASP: minimalPerson()}
	}

	cases := []validationCase[IntermediaryVASP]{
		{name: "valid"},
		{
			name:   "largest sequence",
			change: func(v *IntermediaryVASP) { v.Sequence = maxSequence },
		},
		{
			name:   "smallest sequence",
			change: func(v *IntermediaryVASP) { v.Sequence = -maxSequence },
		},
		{
			name:     "no person",
			change:   func(v *IntermediaryVASP) { v.IntermediaryVASP = Person{} },
			failures: []failure{{"intermediaryVASP", RuleOneOf}},
		},
	}

	testValidate(t, "#/$defs/IntermediaryVASP", valid, cases)

	// The schema tests decode numbers as floating point, which cannot tell these
	// from the limits, so they are not checked against the schema.
	t.Run("sequence out of range", func(t *testing.T) {
		for _, sequence := range []int64{maxSequence + 1, -maxSequence - 1} {
			value := valid()
			value.Sequence = sequence
			requireFailures(t, value.Validate(), failure{"sequence", RuleRange})
		}
	})
}

func TestTransferPathValidate(t *testing.T) {
	first := IntermediaryVASP{IntermediaryVASP: minimalPerson()}
	// use replaces the path with one intermediary for each sequence number.
	use := func(sequences ...int64) func(*TransferPath) {
		return func(p *TransferPath) {
			p.TransferPath = nil
			for _, sequence := range sequences {
				p.TransferPath = append(p.TransferPath, IntermediaryVASP{IntermediaryVASP: minimalPerson(), Sequence: sequence})
			}
		}
	}
	gap := func(i int) failure {
		return failure{indexPath("transferPath", i) + ".sequence", RuleC12}
	}
	valid := func() TransferPath {
		return TransferPath{TransferPath: []IntermediaryVASP{first}}
	}

	cases := []validationCase[TransferPath]{
		{name: "valid"},
		{
			name:   "no intermediaries",
			change: func(p *TransferPath) { p.TransferPath = nil },
		},
		{
			name:     "invalid intermediary",
			change:   func(p *TransferPath) { p.TransferPath = append(p.TransferPath, IntermediaryVASP{Sequence: 1}) },
			failures: []failure{{"transferPath[1].intermediaryVASP", RuleOneOf}},
		},
		{
			name:     "repeated intermediary",
			change:   func(p *TransferPath) { p.TransferPath = append(p.TransferPath, first) },
			failures: []failure{{"transferPath[1]", RuleUniqueItems}, gap(1)},
		},
		{name: "in order", change: use(0, 1, 2)},
		{name: "out of order", change: use(2, 0, 1)},
		{name: "does not start at zero", change: use(1, 2), failures: []failure{gap(1)}},
		{name: "gap", change: use(0, 2), failures: []failure{gap(1)}},
		{name: "negative", change: use(-1, 0), failures: []failure{gap(0)}},
		{
			// The VASPs differ, so that only the sequence numbers are repeated.
			name: "repeated sequence",
			change: func(p *TransferPath) {
				use(0, 0)(p)
				p.TransferPath[1].IntermediaryVASP.AccountNumbers = []string{"10023909"}
			},
			failures: []failure{gap(1)},
		},
	}

	testValidate(t, "#/properties/transferPath", valid, cases)
}

func TestPayloadMetadataValidate(t *testing.T) {
	valid := func() PayloadMetadata {
		return PayloadMetadata{PayloadVersion: PayloadVersion101_2023}
	}

	cases := []validationCase[PayloadMetadata]{
		{name: "version only"},
		{
			name:   "transliteration method",
			change: func(m *PayloadMetadata) { m.TransliterationMethod = TransliterationHan },
		},
		{
			name:     "no version",
			change:   func(m *PayloadMetadata) { m.PayloadVersion = "" },
			failures: []failure{{"payloadVersion", RuleRequired}},
		},
		{
			name:     "unknown version",
			change:   func(m *PayloadMetadata) { m.PayloadVersion = "102" },
			failures: []failure{{"payloadVersion", RuleCode}},
		},
		{
			name:     "unknown transliteration method",
			change:   func(m *PayloadMetadata) { m.TransliterationMethod = "HANI" },
			failures: []failure{{"transliterationMethod", RuleCode}},
		},
	}

	testValidate(t, "#/properties/payloadMetadata", valid, cases)
}
