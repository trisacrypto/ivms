package ivms

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
)

// fullNaturalPerson returns a natural person with every field set. The address
// uses only the street form, so that the person passes the schema.
func fullNaturalPerson() NaturalPerson {
	return NaturalPerson{
		Name: NaturalPersonName{
			NameIdentifiers: []NaturalPersonNameID{{
				PrimaryIdentifier:   "Wu",
				SecondaryIdentifier: "Xinli",
				NameIdentifierType:  NaturalPersonNameLegal,
			}},
			LocalNameIdentifiers: []LocalNaturalPersonNameID{{
				PrimaryIdentifier:   "吴",
				SecondaryIdentifier: "信利",
				NameIdentifierType:  NaturalPersonNameLegal,
			}},
			PhoneticNameIdentifiers: []LocalNaturalPersonNameID{{
				PrimaryIdentifier:   "Woo",
				SecondaryIdentifier: "Shin Lee",
				NameIdentifierType:  NaturalPersonNameAlias,
			}},
		},
		GeographicAddresses: []Address{{
			AddressType:    AddressTypeHome,
			StreetName:     "Potential Street",
			BuildingNumber: "24",
			Country:        "US",
		}},
		NationalIdentification: &NationalIdentification{
			NationalIdentifier:     "446005",
			NationalIdentifierType: NationalIdentifierPassport,
			CountryOfIssue:         "TZ",
		},
		CustomerIdentification: "1002390",
		DateAndPlaceOfBirth: &DateAndPlaceOfBirth{
			DateOfBirth:  NewDate(1984, time.February, 29),
			PlaceOfBirth: "Walnut, California",
		},
		CountryOfResidence: "TZ",
	}
}

func TestNaturalPerson(t *testing.T) {
	full := fullNaturalPerson()
	testSchemaFields(t, "naturalPerson", full)

	t.Run("schema", func(t *testing.T) {
		require.NoError(t, validateSchema(t, "naturalPerson", full), "a full natural person should be valid")
		require.Error(t, validateSchema(t, "naturalPerson", NaturalPerson{}), "an empty natural person should be invalid")
	})
}

func TestNaturalPersonName(t *testing.T) {
	testSchemaFields(t, "naturalPerson#/properties/name", fullNaturalPerson().Name)
}

func TestNaturalPersonNameID(t *testing.T) {
	testSchemaFields(t, "naturalPerson#/properties/name/properties/nameIdentifier/items", fullNaturalPerson().Name.NameIdentifiers[0])
}

func TestLocalNaturalPersonNameID(t *testing.T) {
	testSchemaFields(t, "naturalPerson#/$defs/LocalNaturalPersonNameID", fullNaturalPerson().Name.LocalNameIdentifiers[0])
}

func TestNaturalPersonNameProto(t *testing.T) {
	native := NaturalPersonName{
		NameIdentifiers: []NaturalPersonNameID{
			{NameIdentifierType: NaturalPersonNameLegal, PrimaryIdentifier: "Wu", SecondaryIdentifier: "Xinli"},
			{NameIdentifierType: NaturalPersonNameMisc, PrimaryIdentifier: "Wu", SecondaryIdentifier: "Lee"},
		},
		LocalNameIdentifiers: []LocalNaturalPersonNameID{
			{NameIdentifierType: NaturalPersonNameBirth, PrimaryIdentifier: "吴", SecondaryIdentifier: "信利"},
		},
		PhoneticNameIdentifiers: []LocalNaturalPersonNameID{
			{NameIdentifierType: NaturalPersonNameAlias, PrimaryIdentifier: "Woo", SecondaryIdentifier: "Shin Lee"},
		},
	}
	msg := &pb.NaturalPersonName{
		NameIdentifiers: []*pb.NaturalPersonNameId{
			{NameIdentifierType: pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_LEGL, PrimaryIdentifier: "Wu", SecondaryIdentifier: "Xinli"},
			{NameIdentifierType: pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_MISC, PrimaryIdentifier: "Wu", SecondaryIdentifier: "Lee"},
		},
		LocalNameIdentifiers: []*pb.LocalNaturalPersonNameId{
			{NameIdentifierType: pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_BIRT, PrimaryIdentifier: "吴", SecondaryIdentifier: "信利"},
		},
		PhoneticNameIdentifiers: []*pb.LocalNaturalPersonNameId{
			{NameIdentifierType: pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_ALIA, PrimaryIdentifier: "Woo", SecondaryIdentifier: "Shin Lee"},
		},
	}

	testConversion(t, native, msg)

	t.Run("empty", func(t *testing.T) {
		got, err := NaturalPersonName{}.Proto()
		require.NoError(t, err, "an empty name should convert")
		require.Equal(t, &pb.NaturalPersonName{}, got, "no field should be set")

		var back NaturalPersonName
		require.NoError(t, back.FromProto(got), "an empty message should convert")
		require.Equal(t, NaturalPersonName{}, back, "no field should be set")
	})

	t.Run("missing type", func(t *testing.T) {
		name := NaturalPersonName{LocalNameIdentifiers: []LocalNaturalPersonNameID{{PrimaryIdentifier: "吴"}}}
		_, err := name.Proto()
		require.ErrorIs(t, err, ErrUnknownCode, "a name with no type should not become MISC")
		require.ErrorContains(t, err, "localNameIdentifier[0]: nameIdentifierType:", "the error should locate the field")
	})

	t.Run("unknown enum", func(t *testing.T) {
		bad := &pb.NaturalPersonName{PhoneticNameIdentifiers: []*pb.LocalNaturalPersonNameId{{NameIdentifierType: 99}}}
		got := native
		err := got.FromProto(bad)
		require.ErrorIs(t, err, ErrUnknownCode, "an unknown number should be rejected")
		require.ErrorContains(t, err, "phoneticNameIdentifier[0]: nameIdentifierType:", "the error should locate the field")
		require.Equal(t, native, got, "the name should be unchanged on an error")
	})
}

func TestNaturalPersonProto(t *testing.T) {
	native := fullNaturalPerson()
	msg := &pb.NaturalPerson{
		Name:                   must(native.Name.Proto()),
		GeographicAddresses:    []*pb.Address{must(native.GeographicAddresses[0].Proto())},
		NationalIdentification: must(native.NationalIdentification.Proto()),
		CustomerIdentification: native.CustomerIdentification,
		DateAndPlaceOfBirth:    must(native.DateAndPlaceOfBirth.Proto()),
		CountryOfResidence:     native.CountryOfResidence,
	}

	testConversion(t, native, msg)

	t.Run("empty", func(t *testing.T) {
		got, err := NaturalPerson{}.Proto()
		require.NoError(t, err, "an empty person should convert")
		require.Equal(t, &pb.NaturalPerson{}, got, "no field should be set")

		var back NaturalPerson
		require.NoError(t, back.FromProto(got), "an empty message should convert")
		require.Equal(t, NaturalPerson{}, back, "optional fields should stay unset")
	})

	t.Run("errors", func(t *testing.T) {
		bad := fullNaturalPerson()
		bad.NationalIdentification.NationalIdentifierType = "NOPE"
		_, err := bad.Proto()
		require.ErrorContains(t, err, "nationalIdentification: nationalIdentifierType:", "the error should locate the field")

		got := native
		err = got.FromProto(&pb.NaturalPerson{GeographicAddresses: []*pb.Address{{}}})
		require.ErrorIs(t, err, ErrUnknownCode, "a bad address should be rejected")
		require.ErrorContains(t, err, "geographicAddress[0]: addressType:", "the error should locate the field")
		require.Equal(t, native, got, "the person should be unchanged on an error")
	})
}

func TestNaturalPersonValidate(t *testing.T) {
	valid := func() NaturalPerson {
		return NaturalPerson{Name: NaturalPersonName{
			NameIdentifiers: []NaturalPersonNameID{{PrimaryIdentifier: "Smith", NameIdentifierType: NaturalPersonNameLegal}},
		}}
	}
	address := Address{AddressType: AddressTypeHome, AddressLine: []string{"24 Potential Street"}, Country: "US"}

	cases := []validationCase[NaturalPerson]{
		{name: "required fields only"},
		{
			name:   "every field",
			change: func(p *NaturalPerson) { *p = fullNaturalPerson() },
		},
		{
			name:     "no name",
			change:   func(p *NaturalPerson) { p.Name = NaturalPersonName{} },
			failures: []failure{{"name.nameIdentifier", RuleMinItems}},
		},
		{
			name: "invalid address",
			change: func(p *NaturalPerson) {
				bad := address
				bad.Country = ""
				p.GeographicAddresses = []Address{address, bad}
			},
			failures: []failure{{"geographicAddress[1].country", RuleRequired}},
		},
		{
			name:     "repeated address",
			change:   func(p *NaturalPerson) { p.GeographicAddresses = []Address{address, address} },
			failures: []failure{{"geographicAddress[1]", RuleUniqueItems}},
		},
		{
			name: "invalid national identification",
			change: func(p *NaturalPerson) {
				p.NationalIdentification = &NationalIdentification{NationalIdentifierType: NationalIdentifierPassport}
			},
			failures: []failure{{"nationalIdentification.nationalIdentifier", RuleRequired}},
		},
		{
			name: "invalid date and place of birth",
			change: func(p *NaturalPerson) {
				p.DateAndPlaceOfBirth = &DateAndPlaceOfBirth{DateOfBirth: NewDate(1986, 6, 2)}
			},
			failures: []failure{{"dateAndPlaceOfBirth.placeOfBirth", RuleRequired}},
		},
		{
			name:     "country of residence name",
			change:   func(p *NaturalPerson) { p.CountryOfResidence = "France" },
			failures: []failure{{"countryOfResidence", RulePattern}},
		},
	}
	cases = append(cases, textCases("customerIdentification", 50, func(p *NaturalPerson, s string) { p.CustomerIdentification = s })...)

	testValidate(t, "naturalPerson", valid, cases)
}

func TestNaturalPersonNameValidate(t *testing.T) {
	id := NaturalPersonNameID{PrimaryIdentifier: "Smith", NameIdentifierType: NaturalPersonNameLegal}
	local := LocalNaturalPersonNameID{PrimaryIdentifier: "史密斯", NameIdentifierType: NaturalPersonNameLegal}
	valid := func() NaturalPersonName {
		return NaturalPersonName{NameIdentifiers: []NaturalPersonNameID{id}}
	}

	cases := []validationCase[NaturalPersonName]{
		{name: "valid"},
		{
			name: "local and phonetic names",
			change: func(n *NaturalPersonName) {
				n.LocalNameIdentifiers = []LocalNaturalPersonNameID{local}
				n.PhoneticNameIdentifiers = []LocalNaturalPersonNameID{local}
			},
		},
		{
			name: "legal name after another name",
			change: func(n *NaturalPersonName) {
				alias := NaturalPersonNameID{PrimaryIdentifier: "Smithy", NameIdentifierType: NaturalPersonNameAlias}
				n.NameIdentifiers = []NaturalPersonNameID{alias, id}
			},
		},
		{
			name: "no legal name",
			change: func(n *NaturalPersonName) {
				n.NameIdentifiers[0].NameIdentifierType = NaturalPersonNameAlias
				// A legal name in local characters does not count.
				n.LocalNameIdentifiers = []LocalNaturalPersonNameID{local}
			},
			failures: []failure{{"nameIdentifier", RuleC6}},
		},
		{
			name:     "no names",
			change:   func(n *NaturalPersonName) { n.NameIdentifiers = nil },
			failures: []failure{{"nameIdentifier", RuleMinItems}},
		},
		{
			name:     "empty list of names",
			change:   func(n *NaturalPersonName) { n.NameIdentifiers = []NaturalPersonNameID{} },
			failures: []failure{{"nameIdentifier", RuleMinItems}},
		},
		{
			name: "invalid names",
			change: func(n *NaturalPersonName) {
				n.NameIdentifiers = append(n.NameIdentifiers, NaturalPersonNameID{NameIdentifierType: NaturalPersonNameAlias})
				n.LocalNameIdentifiers = []LocalNaturalPersonNameID{{PrimaryIdentifier: "史密斯"}}
				n.PhoneticNameIdentifiers = []LocalNaturalPersonNameID{{NameIdentifierType: NaturalPersonNameAlias}}
			},
			failures: []failure{
				{"nameIdentifier[1].primaryIdentifier", RuleRequired},
				{"localNameIdentifier[0].nameIdentifierType", RuleRequired},
				{"phoneticNameIdentifier[0].primaryIdentifier", RuleRequired},
			},
		},
		{
			name: "repeated names",
			change: func(n *NaturalPersonName) {
				n.NameIdentifiers = []NaturalPersonNameID{id, id}
				n.LocalNameIdentifiers = []LocalNaturalPersonNameID{local, local}
				n.PhoneticNameIdentifiers = []LocalNaturalPersonNameID{local, local}
			},
			failures: []failure{
				{"nameIdentifier[1]", RuleUniqueItems},
				{"localNameIdentifier[1]", RuleUniqueItems},
				{"phoneticNameIdentifier[1]", RuleUniqueItems},
			},
		},
	}

	testValidate(t, "naturalPerson#/properties/name", valid, cases)
}

func TestNaturalPersonNameIDValidate(t *testing.T) {
	valid := func() NaturalPersonNameID {
		return NaturalPersonNameID{PrimaryIdentifier: "Smith", NameIdentifierType: NaturalPersonNameLegal}
	}

	cases := []validationCase[NaturalPersonNameID]{
		{name: "valid"},
		{
			name:     "no primary identifier",
			change:   func(n *NaturalPersonNameID) { n.PrimaryIdentifier = "" },
			failures: []failure{{"primaryIdentifier", RuleRequired}},
		},
		{
			name:     "no type",
			change:   func(n *NaturalPersonNameID) { n.NameIdentifierType = "" },
			failures: []failure{{"nameIdentifierType", RuleRequired}},
		},
		{
			name:     "unknown type",
			change:   func(n *NaturalPersonNameID) { n.NameIdentifierType = "SHRT" },
			failures: []failure{{"nameIdentifierType", RuleCode}},
		},
	}
	cases = slices.Concat(cases,
		textCases("primaryIdentifier", 100, func(n *NaturalPersonNameID, s string) { n.PrimaryIdentifier = s }),
		textCases("secondaryIdentifier", 100, func(n *NaturalPersonNameID, s string) { n.SecondaryIdentifier = s }),
	)

	testValidate(t, "naturalPerson#/properties/name/properties/nameIdentifier/items", valid, cases)
}

func TestLocalNaturalPersonNameIDValidate(t *testing.T) {
	valid := func() LocalNaturalPersonNameID {
		return LocalNaturalPersonNameID{PrimaryIdentifier: "史密斯", NameIdentifierType: NaturalPersonNameLegal}
	}

	cases := []validationCase[LocalNaturalPersonNameID]{
		{name: "valid"},
		{
			name:     "no primary identifier",
			change:   func(n *LocalNaturalPersonNameID) { n.PrimaryIdentifier = "" },
			failures: []failure{{"primaryIdentifier", RuleRequired}},
		},
		{
			name:     "no type",
			change:   func(n *LocalNaturalPersonNameID) { n.NameIdentifierType = "" },
			failures: []failure{{"nameIdentifierType", RuleRequired}},
		},
		{
			name:     "unknown type",
			change:   func(n *LocalNaturalPersonNameID) { n.NameIdentifierType = "legl" },
			failures: []failure{{"nameIdentifierType", RuleCode}},
		},
	}
	cases = slices.Concat(cases,
		localTextCases("primaryIdentifier", 100, func(n *LocalNaturalPersonNameID, s string) { n.PrimaryIdentifier = s }),
		localTextCases("secondaryIdentifier", 100, func(n *LocalNaturalPersonNameID, s string) { n.SecondaryIdentifier = s }),
	)

	testValidate(t, "naturalPerson#/$defs/LocalNaturalPersonNameID", valid, cases)
}
