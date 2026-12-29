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
