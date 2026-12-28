package ivms

import (
	"testing"

	"github.com/stretchr/testify/require"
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
