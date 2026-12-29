package ivms

import (
	"fmt"

	"go.trisa.dev/ivms/pb"
)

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

// Proto converts the names to their protocol buffer message.
func (n LegalPersonName) Proto() (*pb.LegalPersonName, error) {
	primary, err := sliceToProto("nameIdentifier", n.NameIdentifiers, LegalPersonNameID.Proto)
	if err != nil {
		return nil, err
	}

	local, err := sliceToProto("localNameIdentifier", n.LocalNameIdentifiers, LocalLegalPersonNameID.Proto)
	if err != nil {
		return nil, err
	}

	phonetic, err := sliceToProto("phoneticNameIdentifier", n.PhoneticNameIdentifiers, LocalLegalPersonNameID.Proto)
	if err != nil {
		return nil, err
	}

	return &pb.LegalPersonName{
		NameIdentifiers:         primary,
		LocalNameIdentifiers:    local,
		PhoneticNameIdentifiers: phonetic,
	}, nil
}

// FromProto replaces the names with the contents of a protocol buffer message.
func (n *LegalPersonName) FromProto(msg *pb.LegalPersonName) error {
	if msg == nil {
		*n = LegalPersonName{}
		return nil
	}

	primary, err := sliceFromProto("nameIdentifier", msg.GetNameIdentifiers(), (*LegalPersonNameID).FromProto)
	if err != nil {
		return err
	}

	local, err := sliceFromProto("localNameIdentifier", msg.GetLocalNameIdentifiers(), (*LocalLegalPersonNameID).FromProto)
	if err != nil {
		return err
	}

	phonetic, err := sliceFromProto("phoneticNameIdentifier", msg.GetPhoneticNameIdentifiers(), (*LocalLegalPersonNameID).FromProto)
	if err != nil {
		return err
	}

	*n = LegalPersonName{
		NameIdentifiers:         primary,
		LocalNameIdentifiers:    local,
		PhoneticNameIdentifiers: phonetic,
	}
	return nil
}

// Proto converts the name to its protocol buffer message.
func (n LegalPersonNameID) Proto() (*pb.LegalPersonNameId, error) {
	nameType, err := codeToProto(n.LegalPersonNameIdentifierType, legalPersonNameTypeEnums)
	if err != nil {
		return nil, fmt.Errorf("legalPersonNameIdentifierType: %w", err)
	}

	return &pb.LegalPersonNameId{
		LegalPersonName:               n.LegalPersonName,
		LegalPersonNameIdentifierType: nameType,
	}, nil
}

// FromProto replaces the name with the contents of a protocol buffer message.
func (n *LegalPersonNameID) FromProto(msg *pb.LegalPersonNameId) error {
	if msg == nil {
		*n = LegalPersonNameID{}
		return nil
	}

	nameType, err := codeFromProto(msg.GetLegalPersonNameIdentifierType(), legalPersonNameTypeEnums)
	if err != nil {
		return fmt.Errorf("legalPersonNameIdentifierType: %w", err)
	}

	*n = LegalPersonNameID{
		LegalPersonNameIdentifierType: nameType,
		LegalPersonName:               msg.GetLegalPersonName(),
	}
	return nil
}

// Proto converts the name to its protocol buffer message.
func (n LocalLegalPersonNameID) Proto() (*pb.LocalLegalPersonNameId, error) {
	nameType, err := codeToProto(n.LegalPersonNameIdentifierType, legalPersonNameTypeEnums)
	if err != nil {
		return nil, fmt.Errorf("legalPersonNameIdentifierType: %w", err)
	}

	return &pb.LocalLegalPersonNameId{
		LegalPersonName:               n.LegalPersonName,
		LegalPersonNameIdentifierType: nameType,
	}, nil
}

// FromProto replaces the name with the contents of a protocol buffer message.
func (n *LocalLegalPersonNameID) FromProto(msg *pb.LocalLegalPersonNameId) error {
	if msg == nil {
		*n = LocalLegalPersonNameID{}
		return nil
	}

	nameType, err := codeFromProto(msg.GetLegalPersonNameIdentifierType(), legalPersonNameTypeEnums)
	if err != nil {
		return fmt.Errorf("legalPersonNameIdentifierType: %w", err)
	}

	*n = LocalLegalPersonNameID{
		LegalPersonNameIdentifierType: nameType,
		LegalPersonName:               msg.GetLegalPersonName(),
	}
	return nil
}
