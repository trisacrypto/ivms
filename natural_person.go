package ivms

// NaturalPerson is a uniquely distinguishable individual; one single person.
type NaturalPerson struct {
	// The distinct words used to identify the individual.
	Name NaturalPersonName `json:"name" msgpack:"name"`

	// The locations at which the person may be communicated with.
	GeographicAddresses []Address `json:"geographicAddress,omitempty" msgpack:"geographicAddress,omitempty"`

	// An identifier used by governments to uniquely identify the person.
	NationalIdentification *NationalIdentification `json:"nationalIdentification,omitempty" msgpack:"nationalIdentification,omitempty"`

	// An identifier that uniquely identifies the person to the institution in context.
	CustomerIdentification string `json:"customerIdentification,omitempty" msgpack:"customerIdentification,omitempty"`

	// When and where the person was born.
	DateAndPlaceOfBirth *DateAndPlaceOfBirth `json:"dateAndPlaceOfBirth,omitempty" msgpack:"dateAndPlaceOfBirth,omitempty"`

	// The country in which the person has their home, as an ISO 3166-1 alpha-2 code or XX.
	CountryOfResidence string `json:"countryOfResidence,omitempty" msgpack:"countryOfResidence,omitempty"`
}

// NaturalPersonName is every name by which a natural person is identified.
type NaturalPersonName struct {
	// Full names, separated into primary and secondary identifiers.
	NameIdentifiers []NaturalPersonNameID `json:"nameIdentifier" msgpack:"nameIdentifier,allownil"`

	// Full names written in local characters.
	LocalNameIdentifiers []LocalNaturalPersonNameID `json:"localNameIdentifier,omitempty" msgpack:"localNameIdentifier,omitempty"`

	// Alternate representations of names that correspond to the way they are
	// pronounced.
	PhoneticNameIdentifiers []LocalNaturalPersonNameID `json:"phoneticNameIdentifier,omitempty" msgpack:"phoneticNameIdentifier,omitempty"`
}

// NaturalPersonNameID is a full name in Latin characters, separated into a
// primary and a secondary identifier.
type NaturalPersonNameID struct {
	// The nature of the name.
	NameIdentifierType NaturalPersonNameTypeCode `json:"nameIdentifierType" msgpack:"nameIdentifierType"`

	// The family, maiden, married, or main name, or the entire name where it
	// cannot be divided into two parts.
	PrimaryIdentifier string `json:"primaryIdentifier" msgpack:"primaryIdentifier"`

	// Forenames, given names, initials, prefixes, suffixes, and any other
	// secondary names.
	SecondaryIdentifier string `json:"secondaryIdentifier,omitempty" msgpack:"secondaryIdentifier,omitempty"`
}

// LocalNaturalPersonNameID is a full name in local characters or spelled as it
// is pronounced, separated into a primary and a secondary identifier.
type LocalNaturalPersonNameID struct {
	// The nature of the name.
	NameIdentifierType NaturalPersonNameTypeCode `json:"nameIdentifierType" msgpack:"nameIdentifierType"`

	// The family, maiden, married, or main name, or the entire name where it
	// cannot be divided into two parts.
	PrimaryIdentifier string `json:"primaryIdentifier" msgpack:"primaryIdentifier"`

	// Forenames, given names, initials, prefixes, suffixes, and any other
	// secondary names.
	SecondaryIdentifier string `json:"secondaryIdentifier,omitempty" msgpack:"secondaryIdentifier,omitempty"`
}
