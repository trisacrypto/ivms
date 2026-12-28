package ivms

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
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
