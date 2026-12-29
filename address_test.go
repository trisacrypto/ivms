package ivms

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.trisa.dev/ivms/pb"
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

func TestAddressProto(t *testing.T) {
	native := Address{
		AddressType:        AddressTypeHome,
		Department:         "department",
		SubDepartment:      "sub-department",
		StreetName:         "street",
		BuildingNumber:     "24",
		BuildingName:       "building",
		Floor:              "floor",
		PostBox:            "post box",
		Room:               "room",
		PostCode:           "post code",
		TownName:           "town",
		TownLocationName:   "location",
		DistrictName:       "district",
		CountrySubDivision: "TN",
		AddressLine:        []string{"line 1", "line 2"},
		Country:            "US",
	}
	msg := &pb.Address{
		AddressType:        pb.AddressTypeCode_ADDRESS_TYPE_CODE_HOME,
		Department:         "department",
		SubDepartment:      "sub-department",
		StreetName:         "street",
		BuildingNumber:     "24",
		BuildingName:       "building",
		Floor:              "floor",
		PostBox:            "post box",
		Room:               "room",
		PostCode:           "post code",
		TownName:           "town",
		TownLocationName:   "location",
		DistrictName:       "district",
		CountrySubDivision: "TN",
		AddressLine:        []string{"line 1", "line 2"},
		Country:            "US",
	}

	testConversion(t, native, msg)

	t.Run("lines are copied", func(t *testing.T) {
		got, err := native.Proto()
		require.NoError(t, err, "the address should convert")
		got.AddressLine[0] = "changed"
		require.Equal(t, "line 1", native.AddressLine[0], "the message should not share the address lines")
	})

	t.Run("empty", func(t *testing.T) {
		_, err := Address{}.Proto()
		require.ErrorIs(t, err, ErrUnknownCode, "the address type is required")
		require.ErrorContains(t, err, "addressType:", "the error should name the field")

		got := native
		require.ErrorIs(t, got.FromProto(&pb.Address{}), ErrUnknownCode, "the unset type has no code")
		require.Equal(t, native, got, "the address should be unchanged on an error")
	})
}
