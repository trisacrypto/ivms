package ivms

import (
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
