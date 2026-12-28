package ivms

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
