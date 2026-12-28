package ivms

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddress(t *testing.T) {
	full := Address{
		AddressType:        AddressTypeGeographic,
		Department:         "Accounts",
		SubDepartment:      "Treasury",
		StreetName:         "Potential Street",
		BuildingNumber:     "24",
		BuildingName:       "Weathering Views",
		Floor:              "3",
		PostBox:            "1234",
		Room:               "12B",
		PostCode:           "91765",
		TownName:           "Walnut",
		TownLocationName:   "Old Town",
		DistrictName:       "East",
		CountrySubDivision: "California",
		AddressLine:        []string{"24 Potential Street"},
		Country:            "US",
	}

	testSchemaFields(t, "address", full)

	t.Run("schema", func(t *testing.T) {
		// Each of the two forms of address is valid on its own.
		street := full
		street.AddressLine = nil
		require.NoError(t, validateSchema(t, "address", street), "a street address should be valid")

		lines := full
		lines.StreetName, lines.BuildingName, lines.BuildingNumber = "", "", ""
		require.NoError(t, validateSchema(t, "address", lines), "an address with address lines should be valid")

		// The schema's oneOf rejects an address with both forms.
		require.Error(t, validateSchema(t, "address", full), "an address with both forms should be invalid")
	})
}
