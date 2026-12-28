package ivms

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNationalIdentification(t *testing.T) {
	full := NationalIdentification{
		NationalIdentifier:     "446005",
		NationalIdentifierType: NationalIdentifierRegistrationAuthority,
		CountryOfIssue:         "TZ",
		RegistrationAuthority:  "RA000553",
	}

	testSchemaFields(t, "nationalIdentification", full)

	t.Run("schema", func(t *testing.T) {
		require.NoError(t, validateSchema(t, "nationalIdentification", full), "a full identification should be valid")
		require.Error(t, validateSchema(t, "nationalIdentification", NationalIdentification{}), "an empty identification should be invalid")
	})
}

func TestDateAndPlaceOfBirth(t *testing.T) {
	const definition = "naturalPerson#/properties/dateAndPlaceOfBirth"
	full := DateAndPlaceOfBirth{
		DateOfBirth:  NewDate(1984, time.February, 29),
		PlaceOfBirth: "Walnut, California",
	}

	testSchemaFields(t, definition, full)

	t.Run("schema", func(t *testing.T) {
		require.NoError(t, validateSchema(t, definition, full), "a full value should be valid")
		require.Error(t, validateSchema(t, definition, DateAndPlaceOfBirth{}), "an unset date should be invalid")
	})
}
