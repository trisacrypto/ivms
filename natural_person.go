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
