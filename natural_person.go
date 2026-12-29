package ivms

import (
	"fmt"

	"go.trisa.dev/ivms/pb"
)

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

//===========================================================================
// Validation
//===========================================================================

// Validate checks the person against the schema, returning [ValidationErrors]
// if it is not valid. It does not apply the extra requirements on originators.
func (p NaturalPerson) Validate() error {
	var v validation
	v.nested("name", p.Name)
	v.items("geographicAddress", p.GeographicAddresses)
	if p.NationalIdentification != nil {
		v.nested("nationalIdentification", p.NationalIdentification)
	}
	v.text("customerIdentification", p.CustomerIdentification, 50)
	if p.DateAndPlaceOfBirth != nil {
		v.nested("dateAndPlaceOfBirth", p.DateAndPlaceOfBirth)
	}
	v.countryCode("countryOfResidence", p.CountryOfResidence, ValidCountryCodeOrXX)
	return v.err()
}

// Validate checks the names against the schema, returning [ValidationErrors] if
// they are not valid.
func (n NaturalPersonName) Validate() error {
	var v validation
	if len(n.NameIdentifiers) == 0 {
		v.fail("nameIdentifier", RuleMinItems, "needs at least one name")
	}
	v.items("nameIdentifier", n.NameIdentifiers)
	v.legalName("nameIdentifier", RuleC6, n.NameIdentifiers, func(id NaturalPersonNameID) bool {
		return id.NameIdentifierType == NaturalPersonNameLegal
	})
	v.items("localNameIdentifier", n.LocalNameIdentifiers)
	v.items("phoneticNameIdentifier", n.PhoneticNameIdentifiers)
	return v.err()
}

// Validate checks the name against the schema, returning [ValidationErrors] if
// it is not valid.
func (n NaturalPersonNameID) Validate() error {
	var v validation
	v.required("nameIdentifierType", n.NameIdentifierType != "")
	v.code("nameIdentifierType", n.NameIdentifierType, naturalPersonNameTypeCodes)
	v.required("primaryIdentifier", n.PrimaryIdentifier != "")
	v.text("primaryIdentifier", n.PrimaryIdentifier, 100)
	v.text("secondaryIdentifier", n.SecondaryIdentifier, 100)
	return v.err()
}

// Validate checks the name against the schema, returning [ValidationErrors] if
// it is not valid.
func (n LocalNaturalPersonNameID) Validate() error {
	var v validation
	v.required("nameIdentifierType", n.NameIdentifierType != "")
	v.code("nameIdentifierType", n.NameIdentifierType, naturalPersonNameTypeCodes)
	v.required("primaryIdentifier", n.PrimaryIdentifier != "")
	v.localText("primaryIdentifier", n.PrimaryIdentifier, 100)
	v.localText("secondaryIdentifier", n.SecondaryIdentifier, 100)
	return v.err()
}

//===========================================================================
// Protocol Buffers
//===========================================================================

// Proto converts the person to its protocol buffer message.
func (p NaturalPerson) Proto() (*pb.NaturalPerson, error) {
	// A name with nothing in it is left unset.
	var name *pb.NaturalPersonName
	if !p.Name.isEmpty() {
		var err error
		if name, err = p.Name.Proto(); err != nil {
			return nil, fmt.Errorf("name: %w", err)
		}
	}

	addresses, err := sliceToProto("geographicAddress", p.GeographicAddresses, Address.Proto)
	if err != nil {
		return nil, err
	}

	identification, err := optionalToProto("nationalIdentification", p.NationalIdentification, NationalIdentification.Proto)
	if err != nil {
		return nil, err
	}

	birth, err := optionalToProto("dateAndPlaceOfBirth", p.DateAndPlaceOfBirth, DateAndPlaceOfBirth.Proto)
	if err != nil {
		return nil, err
	}

	return &pb.NaturalPerson{
		Name:                   name,
		GeographicAddresses:    addresses,
		NationalIdentification: identification,
		CustomerIdentification: p.CustomerIdentification,
		DateAndPlaceOfBirth:    birth,
		CountryOfResidence:     p.CountryOfResidence,
	}, nil
}

// FromProto replaces the person with the contents of a protocol buffer message.
func (p *NaturalPerson) FromProto(msg *pb.NaturalPerson) error {
	if msg == nil {
		*p = NaturalPerson{}
		return nil
	}

	var name NaturalPersonName
	if err := name.FromProto(msg.GetName()); err != nil {
		return fmt.Errorf("name: %w", err)
	}

	addresses, err := sliceFromProto("geographicAddress", msg.GetGeographicAddresses(), (*Address).FromProto)
	if err != nil {
		return err
	}

	identification, err := optionalFromProto("nationalIdentification", msg.GetNationalIdentification(), (*NationalIdentification).FromProto)
	if err != nil {
		return err
	}

	birth, err := optionalFromProto("dateAndPlaceOfBirth", msg.GetDateAndPlaceOfBirth(), (*DateAndPlaceOfBirth).FromProto)
	if err != nil {
		return err
	}

	*p = NaturalPerson{
		Name:                   name,
		GeographicAddresses:    addresses,
		NationalIdentification: identification,
		CustomerIdentification: msg.GetCustomerIdentification(),
		DateAndPlaceOfBirth:    birth,
		CountryOfResidence:     msg.GetCountryOfResidence(),
	}
	return nil
}

// Proto converts the names to their protocol buffer message.
func (n NaturalPersonName) Proto() (*pb.NaturalPersonName, error) {
	primary, err := sliceToProto("nameIdentifier", n.NameIdentifiers, NaturalPersonNameID.Proto)
	if err != nil {
		return nil, err
	}

	local, err := sliceToProto("localNameIdentifier", n.LocalNameIdentifiers, LocalNaturalPersonNameID.Proto)
	if err != nil {
		return nil, err
	}

	phonetic, err := sliceToProto("phoneticNameIdentifier", n.PhoneticNameIdentifiers, LocalNaturalPersonNameID.Proto)
	if err != nil {
		return nil, err
	}

	return &pb.NaturalPersonName{
		NameIdentifiers:         primary,
		LocalNameIdentifiers:    local,
		PhoneticNameIdentifiers: phonetic,
	}, nil
}

// FromProto replaces the names with the contents of a protocol buffer message.
func (n *NaturalPersonName) FromProto(msg *pb.NaturalPersonName) error {
	if msg == nil {
		*n = NaturalPersonName{}
		return nil
	}

	primary, err := sliceFromProto("nameIdentifier", msg.GetNameIdentifiers(), (*NaturalPersonNameID).FromProto)
	if err != nil {
		return err
	}

	local, err := sliceFromProto("localNameIdentifier", msg.GetLocalNameIdentifiers(), (*LocalNaturalPersonNameID).FromProto)
	if err != nil {
		return err
	}

	phonetic, err := sliceFromProto("phoneticNameIdentifier", msg.GetPhoneticNameIdentifiers(), (*LocalNaturalPersonNameID).FromProto)
	if err != nil {
		return err
	}

	*n = NaturalPersonName{
		NameIdentifiers:         primary,
		LocalNameIdentifiers:    local,
		PhoneticNameIdentifiers: phonetic,
	}
	return nil
}

// Proto converts the name to its protocol buffer message.
func (n NaturalPersonNameID) Proto() (*pb.NaturalPersonNameId, error) {
	nameType, err := codeToProto(n.NameIdentifierType, naturalPersonNameTypeEnums)
	if err != nil {
		return nil, fmt.Errorf("nameIdentifierType: %w", err)
	}

	return &pb.NaturalPersonNameId{
		PrimaryIdentifier:   n.PrimaryIdentifier,
		SecondaryIdentifier: n.SecondaryIdentifier,
		NameIdentifierType:  nameType,
	}, nil
}

// FromProto replaces the name with the contents of a protocol buffer message.
func (n *NaturalPersonNameID) FromProto(msg *pb.NaturalPersonNameId) error {
	if msg == nil {
		*n = NaturalPersonNameID{}
		return nil
	}

	nameType, err := codeFromProto(msg.GetNameIdentifierType(), naturalPersonNameTypeEnums)
	if err != nil {
		return fmt.Errorf("nameIdentifierType: %w", err)
	}

	*n = NaturalPersonNameID{
		NameIdentifierType:  nameType,
		PrimaryIdentifier:   msg.GetPrimaryIdentifier(),
		SecondaryIdentifier: msg.GetSecondaryIdentifier(),
	}
	return nil
}

// Proto converts the name to its protocol buffer message.
func (n LocalNaturalPersonNameID) Proto() (*pb.LocalNaturalPersonNameId, error) {
	nameType, err := codeToProto(n.NameIdentifierType, naturalPersonNameTypeEnums)
	if err != nil {
		return nil, fmt.Errorf("nameIdentifierType: %w", err)
	}

	return &pb.LocalNaturalPersonNameId{
		PrimaryIdentifier:   n.PrimaryIdentifier,
		SecondaryIdentifier: n.SecondaryIdentifier,
		NameIdentifierType:  nameType,
	}, nil
}

// FromProto replaces the name with the contents of a protocol buffer message.
func (n *LocalNaturalPersonNameID) FromProto(msg *pb.LocalNaturalPersonNameId) error {
	if msg == nil {
		*n = LocalNaturalPersonNameID{}
		return nil
	}

	nameType, err := codeFromProto(msg.GetNameIdentifierType(), naturalPersonNameTypeEnums)
	if err != nil {
		return fmt.Errorf("nameIdentifierType: %w", err)
	}

	*n = LocalNaturalPersonNameID{
		NameIdentifierType:  nameType,
		PrimaryIdentifier:   msg.GetPrimaryIdentifier(),
		SecondaryIdentifier: msg.GetSecondaryIdentifier(),
	}
	return nil
}

// isEmpty reports whether there is no name of any kind.
func (n NaturalPersonName) isEmpty() bool {
	return len(n.NameIdentifiers) == 0 && len(n.LocalNameIdentifiers) == 0 && len(n.PhoneticNameIdentifiers) == 0
}
