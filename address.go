package ivms

import (
	"fmt"

	"go.trisa.dev/ivms/pb"
)

// Address holds the particulars of a location at which a person may be
// communicated with. It needs either at least one address line, or a street name
// with a building name or number. The schema accepts only one of those two
// forms in a single address.
type Address struct {
	// The nature of the address.
	AddressType AddressTypeCode `json:"addressType" msgpack:"addressType"`

	// A division of a large organization or building.
	Department string `json:"department,omitempty" msgpack:"department,omitempty"`

	// A sub-division of a large organization or building.
	SubDepartment string `json:"subDepartment,omitempty" msgpack:"subDepartment,omitempty"`

	// The name of a street or thoroughfare.
	StreetName string `json:"streetName,omitempty" msgpack:"streetName,omitempty"`

	// The number that identifies the position of a building on a street.
	BuildingNumber string `json:"buildingNumber,omitempty" msgpack:"buildingNumber,omitempty"`

	// The name of the building or house.
	BuildingName string `json:"buildingName,omitempty" msgpack:"buildingName,omitempty"`

	// The floor or story within a building.
	Floor string `json:"floor,omitempty" msgpack:"floor,omitempty"`

	// A numbered box in a post office, assigned to a person or organization,
	// where letters are kept until called for.
	PostBox string `json:"postBox,omitempty" msgpack:"postBox,omitempty"`

	// The building room number.
	Room string `json:"room,omitempty" msgpack:"room,omitempty"`

	// The letters or numbers added to a postal address to help sort mail.
	PostCode string `json:"postcode,omitempty" msgpack:"postcode,omitempty"`

	// The name of a built-up area with defined boundaries and a local
	// government.
	TownName string `json:"townName,omitempty" msgpack:"townName,omitempty"`

	// A specific location name within the town.
	TownLocationName string `json:"townLocationName,omitempty" msgpack:"townLocationName,omitempty"`

	// A subdivision within a country subdivision.
	DistrictName string `json:"districtName,omitempty" msgpack:"districtName,omitempty"`

	// A subdivision of a country, such as a state, region, province,
	// department, or county.
	CountrySubDivision string `json:"countrySubDivision,omitempty" msgpack:"countrySubDivision,omitempty"`

	// Free format text that locates and identifies the address, as defined by
	// postal services. At most seven lines.
	AddressLine []string `json:"addressLine,omitempty" msgpack:"addressLine,omitempty"`

	// The ISO 3166-1 alpha-2 code of the country.
	Country string `json:"country" msgpack:"country"`
}

//===========================================================================
// Validation
//===========================================================================

// maxAddressLines is the most lines that an address may have.
const maxAddressLines = 7

// Validate checks the address against the schema, returning [ValidationErrors]
// if it is not valid. The country must be an ISO 3166-1 code, not XX.
func (a Address) Validate() error {
	var v validation
	v.required("addressType", a.AddressType != "")
	v.code("addressType", a.AddressType, addressTypeCodes)

	v.text("department", a.Department, 50)
	v.text("subDepartment", a.SubDepartment, 70)
	v.text("streetName", a.StreetName, 70)
	v.text("buildingNumber", a.BuildingNumber, 16)
	v.text("buildingName", a.BuildingName, 35)
	v.text("floor", a.Floor, 70)
	v.text("postBox", a.PostBox, 16)
	v.text("room", a.Room, 70)
	v.text("postcode", a.PostCode, 16)
	v.text("townName", a.TownName, 35)
	v.text("townLocationName", a.TownLocationName, 35)
	v.text("districtName", a.DistrictName, 35)
	v.text("countrySubDivision", a.CountrySubDivision, 35)

	if len(a.AddressLine) > maxAddressLines {
		v.fail("addressLine", RuleMaxItems, "has more than %d lines", maxAddressLines)
	}
	for i, line := range a.AddressLine {
		// A line that is in the list may not be empty.
		path := indexPath("addressLine", i)
		v.required(path, line != "")
		v.text(path, line, 70)
	}
	v.uniqueItems("addressLine", a.AddressLine)

	v.required("country", a.Country != "")
	v.countryCode("country", a.Country, ValidCountryCode)

	// The schema accepts exactly one of the two forms of address.
	lines := len(a.AddressLine) > 0
	street := a.StreetName != "" && (a.BuildingName != "" || a.BuildingNumber != "")
	switch {
	case lines && street:
		v.fail("", RuleC8, "cannot have both address lines and a street name with a building")
	case !lines && !street:
		v.fail("", RuleC8, "needs address lines, or a street name with a building name or number")
	}

	return v.err()
}

//===========================================================================
// Protocol Buffers
//===========================================================================

// Proto converts the address to its protocol buffer message.
func (a Address) Proto() (*pb.Address, error) {
	addressType, err := codeToProto(a.AddressType, addressTypeEnums)
	if err != nil {
		return nil, fmt.Errorf("addressType: %w", err)
	}

	return &pb.Address{
		AddressType:        addressType,
		Department:         a.Department,
		SubDepartment:      a.SubDepartment,
		StreetName:         a.StreetName,
		BuildingNumber:     a.BuildingNumber,
		BuildingName:       a.BuildingName,
		Floor:              a.Floor,
		PostBox:            a.PostBox,
		Room:               a.Room,
		PostCode:           a.PostCode,
		TownName:           a.TownName,
		TownLocationName:   a.TownLocationName,
		DistrictName:       a.DistrictName,
		CountrySubDivision: a.CountrySubDivision,
		AddressLine:        append([]string(nil), a.AddressLine...),
		Country:            a.Country,
	}, nil
}

// FromProto replaces the address with the contents of a protocol buffer message.
func (a *Address) FromProto(msg *pb.Address) error {
	if msg == nil {
		*a = Address{}
		return nil
	}

	addressType, err := codeFromProto(msg.GetAddressType(), addressTypeEnums)
	if err != nil {
		return fmt.Errorf("addressType: %w", err)
	}

	*a = Address{
		AddressType:        addressType,
		Department:         msg.GetDepartment(),
		SubDepartment:      msg.GetSubDepartment(),
		StreetName:         msg.GetStreetName(),
		BuildingNumber:     msg.GetBuildingNumber(),
		BuildingName:       msg.GetBuildingName(),
		Floor:              msg.GetFloor(),
		PostBox:            msg.GetPostBox(),
		Room:               msg.GetRoom(),
		PostCode:           msg.GetPostCode(),
		TownName:           msg.GetTownName(),
		TownLocationName:   msg.GetTownLocationName(),
		DistrictName:       msg.GetDistrictName(),
		CountrySubDivision: msg.GetCountrySubDivision(),
		AddressLine:        append([]string(nil), msg.GetAddressLine()...),
		Country:            msg.GetCountry(),
	}
	return nil
}
