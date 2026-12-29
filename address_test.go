package ivms

import (
	"slices"
	"strconv"
	"strings"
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

func TestAddressValidate(t *testing.T) {
	// A street address. Cases with address lines remove the street.
	valid := func() Address {
		return Address{
			AddressType:    AddressTypeHome,
			StreetName:     "Potential Street",
			BuildingNumber: "24",
			Country:        "US",
		}
	}
	useLines := func(a *Address, lines ...string) {
		a.StreetName, a.BuildingNumber, a.AddressLine = "", "", lines
	}
	numbered := func(count int) (lines []string) {
		for i := range count {
			lines = append(lines, "line "+strconv.Itoa(i))
		}
		return lines
	}

	cases := []validationCase[Address]{
		{name: "street with a building number"},
		{
			name:   "street with a building name",
			change: func(a *Address) { a.BuildingNumber, a.BuildingName = "", "Weathering Views" },
		},
		{
			name:   "seven address lines",
			change: func(a *Address) { useLines(a, numbered(7)...) },
		},
		{
			name:   "street name and address lines without a building",
			change: func(a *Address) { a.BuildingNumber, a.AddressLine = "", []string{"24"} },
		},
		{
			name:     "no address type",
			change:   func(a *Address) { a.AddressType = "" },
			failures: []failure{{"addressType", RuleRequired}},
		},
		{
			name:     "unknown address type",
			change:   func(a *Address) { a.AddressType = "home" },
			failures: []failure{{"addressType", RuleCode}},
		},
		{
			name:     "no country",
			change:   func(a *Address) { a.Country = "" },
			failures: []failure{{"country", RuleRequired}},
		},
		{
			name:     "lowercase country",
			change:   func(a *Address) { a.Country = "us" },
			failures: []failure{{"country", RulePattern}},
		},
		{
			name:     "three letter country",
			change:   func(a *Address) { a.Country = "USA" },
			failures: []failure{{"country", RulePattern}},
		},
		{
			name:     "eight address lines",
			change:   func(a *Address) { useLines(a, numbered(8)...) },
			failures: []failure{{"addressLine", RuleMaxItems}},
		},
		{
			name:     "empty address line",
			change:   func(a *Address) { useLines(a, "") },
			failures: []failure{{"addressLine[0]", RuleRequired}},
		},
		{
			name:     "long address line",
			change:   func(a *Address) { useLines(a, strings.Repeat("a", 71)) },
			failures: []failure{{"addressLine[0]", RuleMaxLength}},
		},
		{
			name:     "repeated address line",
			change:   func(a *Address) { useLines(a, "line", "line") },
			failures: []failure{{"addressLine[1]", RuleUniqueItems}},
		},
		{
			name:     "neither form",
			change:   func(a *Address) { a.BuildingNumber = "" },
			failures: []failure{{"", RuleC8}},
		},
		{
			name:     "both forms",
			change:   func(a *Address) { a.AddressLine = []string{"24 Potential Street"} },
			failures: []failure{{"", RuleC8}},
		},
		{
			name:   "every failure is reported",
			change: func(a *Address) { *a = Address{} },
			failures: []failure{
				{"addressType", RuleRequired},
				{"country", RuleRequired},
				{"", RuleC8},
			},
		},
	}

	// The street name and building fields keep the address in its street form.
	for _, field := range []struct {
		name  string
		limit int
		set   func(*Address, string)
	}{
		{"department", 50, func(a *Address, s string) { a.Department = s }},
		{"subDepartment", 70, func(a *Address, s string) { a.SubDepartment = s }},
		{"streetName", 70, func(a *Address, s string) { a.StreetName = s }},
		{"buildingNumber", 16, func(a *Address, s string) { a.BuildingNumber = s }},
		{"buildingName", 35, func(a *Address, s string) { a.BuildingName = s }},
		{"floor", 70, func(a *Address, s string) { a.Floor = s }},
		{"postBox", 16, func(a *Address, s string) { a.PostBox = s }},
		{"room", 70, func(a *Address, s string) { a.Room = s }},
		{"postcode", 16, func(a *Address, s string) { a.PostCode = s }},
		{"townName", 35, func(a *Address, s string) { a.TownName = s }},
		{"townLocationName", 35, func(a *Address, s string) { a.TownLocationName = s }},
		{"districtName", 35, func(a *Address, s string) { a.DistrictName = s }},
		{"countrySubDivision", 35, func(a *Address, s string) { a.CountrySubDivision = s }},
	} {
		cases = slices.Concat(cases, textCases(field.name, field.limit, field.set))
	}

	testValidate(t, "address", valid, cases)
}
