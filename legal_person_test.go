package ivms

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
)

// fullLegalPerson returns a legal person with every field set. The address uses
// only the address line form, so that the person passes the schema.
func fullLegalPerson() LegalPerson {
	return LegalPerson{
		Name: LegalPersonName{
			NameIdentifiers: []LegalPersonNameID{{
				LegalPersonName:               "ABC Limited",
				LegalPersonNameIdentifierType: LegalPersonNameLegal,
			}},
			LocalNameIdentifiers: []LocalLegalPersonNameID{{
				LegalPersonName:               "ABC有限公司",
				LegalPersonNameIdentifierType: LegalPersonNameLegal,
			}},
			PhoneticNameIdentifiers: []LocalLegalPersonNameID{{
				LegalPersonName:               "Ay Bee See",
				LegalPersonNameIdentifierType: LegalPersonNameTrading,
			}},
		},
		GeographicAddresses: []Address{{
			AddressType: AddressTypeBusiness,
			AddressLine: []string{"24 Potential Street"},
			Country:     "US",
		}},
		CustomerIdentification: "1002390",
		NationalIdentification: &NationalIdentification{
			NationalIdentifier:     "446005",
			NationalIdentifierType: NationalIdentifierRegistrationAuthority,
			RegistrationAuthority:  "RA000553",
		},
		CountryOfRegistration: "US",
	}
}

func TestLegalPerson(t *testing.T) {
	full := fullLegalPerson()
	testSchemaFields(t, "legalPerson", full)

	t.Run("schema", func(t *testing.T) {
		require.NoError(t, validateSchema(t, "legalPerson", full), "a full legal person should be valid")
		require.Error(t, validateSchema(t, "legalPerson", LegalPerson{}), "an empty legal person should be invalid")
	})
}

func TestLegalPersonName(t *testing.T) {
	testSchemaFields(t, "legalPerson#/properties/name", fullLegalPerson().Name)
}

func TestLegalPersonNameID(t *testing.T) {
	testSchemaFields(t, "legalPerson#/properties/name/properties/nameIdentifier/items", fullLegalPerson().Name.NameIdentifiers[0])
}

func TestLocalLegalPersonNameID(t *testing.T) {
	testSchemaFields(t, "legalPerson#/$defs/LocalLegalPersonNameID", fullLegalPerson().Name.LocalNameIdentifiers[0])
}

func TestLegalPersonNameProto(t *testing.T) {
	native := LegalPersonName{
		NameIdentifiers: []LegalPersonNameID{
			{LegalPersonNameIdentifierType: LegalPersonNameLegal, LegalPersonName: "ABC Limited"},
		},
		LocalNameIdentifiers: []LocalLegalPersonNameID{
			{LegalPersonNameIdentifierType: LegalPersonNameShort, LegalPersonName: "ABC有限公司"},
		},
		PhoneticNameIdentifiers: []LocalLegalPersonNameID{
			{LegalPersonNameIdentifierType: LegalPersonNameTrading, LegalPersonName: "Ay Bee See"},
		},
	}
	msg := &pb.LegalPersonName{
		NameIdentifiers: []*pb.LegalPersonNameId{
			{LegalPersonNameIdentifierType: pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_LEGL, LegalPersonName: "ABC Limited"},
		},
		LocalNameIdentifiers: []*pb.LocalLegalPersonNameId{
			{LegalPersonNameIdentifierType: pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_SHRT, LegalPersonName: "ABC有限公司"},
		},
		PhoneticNameIdentifiers: []*pb.LocalLegalPersonNameId{
			{LegalPersonNameIdentifierType: pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_TRAD, LegalPersonName: "Ay Bee See"},
		},
	}

	testConversion(t, native, msg)

	t.Run("empty", func(t *testing.T) {
		got, err := LegalPersonName{}.Proto()
		require.NoError(t, err, "an empty name should convert")
		require.Equal(t, &pb.LegalPersonName{}, got, "no field should be set")
	})

	t.Run("missing type", func(t *testing.T) {
		_, err := LegalPersonName{NameIdentifiers: []LegalPersonNameID{{LegalPersonName: "ABC"}}}.Proto()
		require.ErrorIs(t, err, ErrUnknownCode, "a name with no type should be rejected")
		require.ErrorContains(t, err, "nameIdentifier[0]: legalPersonNameIdentifierType:", "the error should locate the field")
	})

	t.Run("unset enum", func(t *testing.T) {
		bad := &pb.LegalPersonName{NameIdentifiers: []*pb.LegalPersonNameId{{LegalPersonName: "ABC"}}}
		got := native
		require.ErrorIs(t, got.FromProto(bad), ErrUnknownCode, "the unset type has no code")
		require.Equal(t, native, got, "the name should be unchanged on an error")
	})
}

func TestLegalPersonProto(t *testing.T) {
	native := fullLegalPerson()
	msg := &pb.LegalPerson{
		Name:                   must(native.Name.Proto()),
		GeographicAddresses:    []*pb.Address{must(native.GeographicAddresses[0].Proto())},
		NationalIdentification: must(native.NationalIdentification.Proto()),
		CustomerIdentification: native.CustomerIdentification,
		CountryOfRegistration:  native.CountryOfRegistration,
	}

	testConversion(t, native, msg)

	t.Run("empty", func(t *testing.T) {
		got, err := LegalPerson{}.Proto()
		require.NoError(t, err, "an empty person should convert")
		require.Equal(t, &pb.LegalPerson{}, got, "no field should be set")

		var back LegalPerson
		require.NoError(t, back.FromProto(got), "an empty message should convert")
		require.Equal(t, LegalPerson{}, back, "optional fields should stay unset")
	})

	t.Run("errors", func(t *testing.T) {
		bad := fullLegalPerson()
		bad.NationalIdentification.NationalIdentifierType = "NOPE"
		_, err := bad.Proto()
		require.ErrorContains(t, err, "nationalIdentification: nationalIdentifierType:", "the error should locate the field")

		got := native
		err = got.FromProto(&pb.LegalPerson{GeographicAddresses: []*pb.Address{{}}})
		require.ErrorIs(t, err, ErrUnknownCode, "a bad address should be rejected")
		require.ErrorContains(t, err, "geographicAddress[0]: addressType:", "the error should locate the field")
		require.Equal(t, native, got, "the person should be unchanged on an error")
	})

	t.Run("customer number", func(t *testing.T) {
		testCases := []struct {
			name string
			msg  *pb.LegalPerson
		}{
			{
				name: "number only",
				//lint:ignore SA1019 the deprecated field is still read
				msg: &pb.LegalPerson{CustomerNumber: "1002390"},
			},
			{
				name: "both the same",
				//lint:ignore SA1019 the deprecated field is still read
				msg: &pb.LegalPerson{CustomerNumber: "1002390", CustomerIdentification: "1002390"},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				var got LegalPerson
				require.NoError(t, got.FromProto(tc.msg), "the message should convert")
				require.Equal(t, "1002390", got.CustomerIdentification, "the number should be the identification")
			})
		}

		got := native
		//lint:ignore SA1019 the deprecated field is still read
		err := got.FromProto(&pb.LegalPerson{CustomerNumber: "1", CustomerIdentification: "2"})
		require.ErrorIs(t, err, ErrConflictingValues, "two different identifications should be rejected")
		require.Equal(t, native, got, "the person should be unchanged on an error")
	})
}

func TestLegalPersonValidate(t *testing.T) {
	valid := func() LegalPerson {
		return LegalPerson{Name: LegalPersonName{
			NameIdentifiers: []LegalPersonNameID{{LegalPersonName: "ACME", LegalPersonNameIdentifierType: LegalPersonNameLegal}},
		}}
	}
	address := Address{AddressType: AddressTypeGeographic, AddressLine: []string{"24 Potential Street"}, Country: "US"}

	cases := []validationCase[LegalPerson]{
		{name: "required fields only"},
		{
			name:   "every field",
			change: func(p *LegalPerson) { *p = fullLegalPerson() },
		},
		{
			name:     "no name",
			change:   func(p *LegalPerson) { p.Name = LegalPersonName{} },
			failures: []failure{{"name.nameIdentifier", RuleMinItems}},
		},
		{
			name: "invalid address",
			change: func(p *LegalPerson) {
				bad := address
				bad.AddressType = ""
				p.GeographicAddresses = []Address{bad}
			},
			failures: []failure{{"geographicAddress[0].addressType", RuleRequired}},
		},
		{
			name:     "repeated address",
			change:   func(p *LegalPerson) { p.GeographicAddresses = []Address{address, address} },
			failures: []failure{{"geographicAddress[1]", RuleUniqueItems}},
		},
		{
			name: "invalid national identification",
			change: func(p *LegalPerson) {
				p.NationalIdentification = &NationalIdentification{NationalIdentifier: "446005"}
			},
			failures: []failure{{"nationalIdentification.nationalIdentifierType", RuleRequired}},
		},
		{
			name:     "lowercase country of registration",
			change:   func(p *LegalPerson) { p.CountryOfRegistration = "us" },
			failures: []failure{{"countryOfRegistration", RulePattern}},
		},
	}
	cases = append(cases, textCases("customerIdentification", 50, func(p *LegalPerson, s string) { p.CustomerIdentification = s })...)

	testValidate(t, "legalPerson", valid, cases)
}

func TestLegalPersonNameValidate(t *testing.T) {
	id := LegalPersonNameID{LegalPersonName: "ACME", LegalPersonNameIdentifierType: LegalPersonNameLegal}
	local := LocalLegalPersonNameID{LegalPersonName: "艾克美", LegalPersonNameIdentifierType: LegalPersonNameLegal}
	valid := func() LegalPersonName {
		return LegalPersonName{NameIdentifiers: []LegalPersonNameID{id}}
	}

	cases := []validationCase[LegalPersonName]{
		{name: "valid"},
		{
			name: "local and phonetic names",
			change: func(n *LegalPersonName) {
				n.LocalNameIdentifiers = []LocalLegalPersonNameID{local}
				n.PhoneticNameIdentifiers = []LocalLegalPersonNameID{local}
			},
		},
		{
			name: "legal name after another name",
			change: func(n *LegalPersonName) {
				trading := LegalPersonNameID{LegalPersonName: "ACME Trading", LegalPersonNameIdentifierType: LegalPersonNameTrading}
				n.NameIdentifiers = []LegalPersonNameID{trading, id}
			},
		},
		{
			name: "no legal name",
			change: func(n *LegalPersonName) {
				n.NameIdentifiers[0].LegalPersonNameIdentifierType = LegalPersonNameTrading
				// A legal name in local characters does not count.
				n.LocalNameIdentifiers = []LocalLegalPersonNameID{local}
			},
			failures: []failure{{"nameIdentifier", RuleC5}},
		},
		{
			name:     "no names",
			change:   func(n *LegalPersonName) { n.NameIdentifiers = nil },
			failures: []failure{{"nameIdentifier", RuleMinItems}},
		},
		{
			name: "invalid names",
			change: func(n *LegalPersonName) {
				n.NameIdentifiers = append(n.NameIdentifiers, LegalPersonNameID{LegalPersonNameIdentifierType: LegalPersonNameShort})
				n.LocalNameIdentifiers = []LocalLegalPersonNameID{{LegalPersonName: "艾克美"}}
				n.PhoneticNameIdentifiers = []LocalLegalPersonNameID{{LegalPersonNameIdentifierType: LegalPersonNameShort}}
			},
			failures: []failure{
				{"nameIdentifier[1].legalPersonName", RuleRequired},
				{"localNameIdentifier[0].legalPersonNameIdentifierType", RuleRequired},
				{"phoneticNameIdentifier[0].legalPersonName", RuleRequired},
			},
		},
		{
			name: "repeated names",
			change: func(n *LegalPersonName) {
				n.NameIdentifiers = []LegalPersonNameID{id, id}
				n.LocalNameIdentifiers = []LocalLegalPersonNameID{local, local}
				n.PhoneticNameIdentifiers = []LocalLegalPersonNameID{local, local}
			},
			failures: []failure{
				{"nameIdentifier[1]", RuleUniqueItems},
				{"localNameIdentifier[1]", RuleUniqueItems},
				{"phoneticNameIdentifier[1]", RuleUniqueItems},
			},
		},
	}

	testValidate(t, "legalPerson#/properties/name", valid, cases)
}

func TestLegalPersonNameIDValidate(t *testing.T) {
	valid := func() LegalPersonNameID {
		return LegalPersonNameID{LegalPersonName: "ACME", LegalPersonNameIdentifierType: LegalPersonNameLegal}
	}

	cases := []validationCase[LegalPersonNameID]{
		{name: "valid"},
		{
			name:     "no name",
			change:   func(n *LegalPersonNameID) { n.LegalPersonName = "" },
			failures: []failure{{"legalPersonName", RuleRequired}},
		},
		{
			name:     "no type",
			change:   func(n *LegalPersonNameID) { n.LegalPersonNameIdentifierType = "" },
			failures: []failure{{"legalPersonNameIdentifierType", RuleRequired}},
		},
		{
			name:     "unknown type",
			change:   func(n *LegalPersonNameID) { n.LegalPersonNameIdentifierType = "ALIA" },
			failures: []failure{{"legalPersonNameIdentifierType", RuleCode}},
		},
	}
	cases = append(cases, textCases("legalPersonName", 100, func(n *LegalPersonNameID, s string) { n.LegalPersonName = s })...)

	testValidate(t, "legalPerson#/properties/name/properties/nameIdentifier/items", valid, cases)
}

func TestLocalLegalPersonNameIDValidate(t *testing.T) {
	valid := func() LocalLegalPersonNameID {
		return LocalLegalPersonNameID{LegalPersonName: "艾克美", LegalPersonNameIdentifierType: LegalPersonNameLegal}
	}

	cases := []validationCase[LocalLegalPersonNameID]{
		{name: "valid"},
		{
			name:     "no name",
			change:   func(n *LocalLegalPersonNameID) { n.LegalPersonName = "" },
			failures: []failure{{"legalPersonName", RuleRequired}},
		},
		{
			name:     "no type",
			change:   func(n *LocalLegalPersonNameID) { n.LegalPersonNameIdentifierType = "" },
			failures: []failure{{"legalPersonNameIdentifierType", RuleRequired}},
		},
		{
			name:     "unknown type",
			change:   func(n *LocalLegalPersonNameID) { n.LegalPersonNameIdentifierType = "legl" },
			failures: []failure{{"legalPersonNameIdentifierType", RuleCode}},
		},
	}
	cases = append(cases, localTextCases("legalPersonName", 100, func(n *LocalLegalPersonNameID, s string) { n.LegalPersonName = s })...)

	testValidate(t, "legalPerson#/$defs/LocalLegalPersonNameID", valid, cases)
}

// TestLegalPersonIdentification checks the C7 and C9 constraints.
func TestLegalPersonIdentification(t *testing.T) {
	const (
		kindPath      = "nationalIdentification.nationalIdentifierType"
		countryPath   = "nationalIdentification.countryOfIssue"
		authorityPath = "nationalIdentification.registrationAuthority"
	)

	valid := fullLegalPerson
	// use replaces the identification of the person.
	use := func(kind NationalIdentifierTypeCode, authority string) func(*LegalPerson) {
		return func(p *LegalPerson) {
			p.NationalIdentification = &NationalIdentification{
				NationalIdentifierType: kind,
				NationalIdentifier:     "52990000000000000196",
				RegistrationAuthority:  authority,
			}
		}
	}

	cases := []validationCase[LegalPerson]{
		{name: "registration authority identifier", change: use(NationalIdentifierRegistrationAuthority, "RA000553")},
		{name: "miscellaneous identifier", change: use(NationalIdentifierMisc, "RA000553")},
		{name: "tax identifier", change: use(NationalIdentifierTax, "RA000553")},
		{name: "LEI", change: use(NationalIdentifierLEI, "")},
		{
			name:     "type for natural persons",
			change:   use(NationalIdentifierPassport, "RA000553"),
			failures: []failure{{kindPath, RuleC7}},
		},
		{
			name:     "no registration authority",
			change:   use(NationalIdentifierTax, ""),
			failures: []failure{{authorityPath, RuleC9}},
		},
		{
			name:     "LEI with a registration authority",
			change:   use(NationalIdentifierLEI, "RA000553"),
			failures: []failure{{authorityPath, RuleC9}},
		},
		{
			name:     "country of issue",
			change:   func(p *LegalPerson) { p.NationalIdentification.CountryOfIssue = "US" },
			failures: []failure{{countryPath, RuleC9}},
		},
		{
			name:     "unknown type",
			change:   use("NOPE", ""),
			failures: []failure{{kindPath, RuleCode}},
		},
	}

	testValidate(t, "legalPerson", valid, cases)
}

// TestLegalPersonLEI checks the C11 constraint.
func TestLegalPersonLEI(t *testing.T) {
	valid := fullLegalPerson
	use := func(identifier string) func(*LegalPerson) {
		return func(p *LegalPerson) {
			p.NationalIdentification = &NationalIdentification{
				NationalIdentifierType: NationalIdentifierLEI,
				NationalIdentifier:     identifier,
			}
		}
	}
	invalid := []failure{{"nationalIdentification.nationalIdentifier", RuleC11}}

	cases := []validationCase[LegalPerson]{
		{name: "valid", change: use("52990000000000000196")},
		{name: "valid with letters", change: use("52990A0B0C0000000113")},
		{name: "wrong check digits", change: use("52990000000000000197"), failures: invalid},
		{name: "letter in check digits", change: use("529900000000000001H5"), failures: invalid},
		{name: "too short", change: use("529900000000000001"), failures: invalid},
		{name: "lowercase", change: use("52990a0b0c0000000113"), failures: invalid},
		{name: "punctuation", change: use("5299-000000000000196"), failures: invalid},
		{
			name:     "no identifier",
			change:   use(""),
			failures: []failure{{"nationalIdentification.nationalIdentifier", RuleRequired}},
		},
		{
			name: "not an LEI",
			change: func(p *LegalPerson) {
				p.NationalIdentification.NationalIdentifier = "52990000000000000197"
			},
		},
	}

	testValidate(t, "legalPerson", valid, cases)
}
