package ivms

// LegalPerson is any entity other than a natural person that can establish a
// permanent customer relationship or own property, such as a company, body
// corporate, foundation, partnership, or association.
type LegalPerson struct {
	// The names of the legal person.
	Name LegalPersonName `json:"name" msgpack:"name"`

	// The addresses of the legal person.
	GeographicAddresses []Address `json:"geographicAddress,omitempty" msgpack:"geographicAddress,omitempty"`

	// An identifier that uniquely identifies the person to the institution in context.
	CustomerIdentification string `json:"customerIdentification,omitempty" msgpack:"customerIdentification,omitempty"`

	// An identifier used by governments to uniquely identify the person.
	NationalIdentification *NationalIdentification `json:"nationalIdentification,omitempty" msgpack:"nationalIdentification,omitempty"`

	// The country in which the legal person is registered, as an ISO 3166-1
	// alpha-2 code or XX.
	CountryOfRegistration string `json:"countryOfRegistration,omitempty" msgpack:"countryOfRegistration,omitempty"`
}

// LegalPersonName is every name by which a legal person is known.
type LegalPersonName struct {
	// Names and their types, in Latin characters.
	NameIdentifiers []LegalPersonNameID `json:"nameIdentifier" msgpack:"nameIdentifier,allownil"`

	// Names written in local characters.
	LocalNameIdentifiers []LocalLegalPersonNameID `json:"localNameIdentifier,omitempty" msgpack:"localNameIdentifier,omitempty"`

	// Alternate representations of names that correspond to the way they are
	// pronounced.
	PhoneticNameIdentifiers []LocalLegalPersonNameID `json:"phoneticNameIdentifier,omitempty" msgpack:"phoneticNameIdentifier,omitempty"`
}

// LegalPersonNameID is a name of a legal person in Latin characters, and its type.
type LegalPersonNameID struct {
	// The nature of the name.
	LegalPersonNameIdentifierType LegalPersonNameTypeCode `json:"legalPersonNameIdentifierType" msgpack:"legalPersonNameIdentifierType"`

	// The name by which the legal person is known.
	LegalPersonName string `json:"legalPersonName" msgpack:"legalPersonName"`
}

// LocalLegalPersonNameID is a name of a legal person in local characters or
// spelled as it is pronounced, and its type.
type LocalLegalPersonNameID struct {
	// The nature of the name.
	LegalPersonNameIdentifierType LegalPersonNameTypeCode `json:"legalPersonNameIdentifierType" msgpack:"legalPersonNameIdentifierType"`

	// The name by which the legal person is known.
	LegalPersonName string `json:"legalPersonName" msgpack:"legalPersonName"`
}
