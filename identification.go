package ivms

// NationalIdentification is a distinct identifier used by governments to
// uniquely identify a natural or legal person.
type NationalIdentification struct {
	// The type of the identifier.
	NationalIdentifierType NationalIdentifierTypeCode `json:"nationalIdentifierType" msgpack:"nationalIdentifierType"`

	// The identifier issued by an appropriate issuing authority.
	NationalIdentifier string `json:"nationalIdentifier" msgpack:"nationalIdentifier"`

	// The country of the issuing authority, as an ISO 3166-1 alpha-2 code or XX.
	CountryOfIssue string `json:"countryOfIssue,omitempty" msgpack:"countryOfIssue,omitempty"`

	// The code of the registration authority from the GLEIF Registration Authorities.
	RegistrationAuthority string `json:"registrationAuthority,omitempty" msgpack:"registrationAuthority,omitempty"`
}

// DateAndPlaceOfBirth records when and where a natural person was born.
type DateAndPlaceOfBirth struct {
	// The date on which the person was born.
	DateOfBirth Date `json:"dateOfBirth" msgpack:"dateOfBirth"`

	// The town, city, suburb, country subdivision, or country where the person was born.
	PlaceOfBirth string `json:"placeOfBirth" msgpack:"placeOfBirth"`
}
