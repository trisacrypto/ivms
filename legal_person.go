package ivms

import (
	"fmt"
	"slices"

	"github.com/trisacrypto/lei"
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

//===========================================================================
// Validation
//===========================================================================

// Validate checks the legal person against the schema, returning
// [ValidationErrors] if it is not valid. It does not apply the extra
// requirements on originators.
func (p LegalPerson) Validate() error {
	var v validation
	v.nested("name", p.Name)
	v.items("geographicAddress", p.GeographicAddresses)
	v.text("customerIdentification", p.CustomerIdentification, 50)
	if p.NationalIdentification != nil {
		v.nested("nationalIdentification", p.NationalIdentification)
		v.legalIdentification("nationalIdentification", *p.NationalIdentification)
	}
	v.countryCode("countryOfRegistration", p.CountryOfRegistration, ValidCountryCodeOrXX)
	return v.err()
}

// legalIdentifierTypes are the types of national identifier that may identify a
// legal person.
var legalIdentifierTypes = []NationalIdentifierTypeCode{
	NationalIdentifierRegistrationAuthority,
	NationalIdentifierMisc,
	NationalIdentifierLEI,
	NationalIdentifierTax,
}

// legalIdentification checks the national identification of a legal person,
// which are the C7, C9, and C11 constraints.
func (v *validation) legalIdentification(path string, id NationalIdentification) {
	if id.CountryOfIssue != "" {
		v.fail(joinPath(path, "countryOfIssue"), RuleC9, "a legal person cannot have a country of issue")
	}

	// A missing or unknown type is reported by its own check, and says nothing
	// about which other values are needed.
	kind := id.NationalIdentifierType
	if !slices.Contains(nationalIdentifierTypeCodes, kind) {
		return
	}

	if !slices.Contains(legalIdentifierTypes, kind) {
		v.fail(joinPath(path, "nationalIdentifierType"), RuleC7, "%q cannot identify a legal person", kind)
	}

	// A missing identifier is reported by its own check.
	if kind == NationalIdentifierLEI && id.NationalIdentifier != "" {
		if err := lei.LEI(id.NationalIdentifier).Check(); err != nil {
			v.fail(joinPath(path, "nationalIdentifier"), RuleC11, "is not a valid LEI: %s", err)
		}
	}

	authority := joinPath(path, "registrationAuthority")
	switch lei := kind == NationalIdentifierLEI; {
	case lei && id.RegistrationAuthority != "":
		v.fail(authority, RuleC9, "an LEI cannot have a registration authority")
	case !lei && id.RegistrationAuthority == "":
		v.fail(authority, RuleC9, "is required unless the identifier is an LEI")
	}
}

// Validate checks the names against the schema, returning [ValidationErrors] if
// they are not valid.
func (n LegalPersonName) Validate() error {
	var v validation
	if len(n.NameIdentifiers) == 0 {
		v.fail("nameIdentifier", RuleMinItems, "needs at least one name")
	}
	v.items("nameIdentifier", n.NameIdentifiers)
	v.legalName("nameIdentifier", RuleC5, n.NameIdentifiers, func(id LegalPersonNameID) bool {
		return id.LegalPersonNameIdentifierType == LegalPersonNameLegal
	})
	v.items("localNameIdentifier", n.LocalNameIdentifiers)
	v.items("phoneticNameIdentifier", n.PhoneticNameIdentifiers)
	return v.err()
}

// Validate checks the name against the schema, returning [ValidationErrors] if
// it is not valid.
func (n LegalPersonNameID) Validate() error {
	var v validation
	v.required("legalPersonNameIdentifierType", n.LegalPersonNameIdentifierType != "")
	v.code("legalPersonNameIdentifierType", n.LegalPersonNameIdentifierType, legalPersonNameTypeCodes)
	v.required("legalPersonName", n.LegalPersonName != "")
	v.text("legalPersonName", n.LegalPersonName, 100)
	return v.err()
}

// Validate checks the name against the schema, returning [ValidationErrors] if
// it is not valid.
func (n LocalLegalPersonNameID) Validate() error {
	var v validation
	v.required("legalPersonNameIdentifierType", n.LegalPersonNameIdentifierType != "")
	v.code("legalPersonNameIdentifierType", n.LegalPersonNameIdentifierType, legalPersonNameTypeCodes)
	v.required("legalPersonName", n.LegalPersonName != "")
	v.localText("legalPersonName", n.LegalPersonName, 100)
	return v.err()
}

//===========================================================================
// Protocol Buffers
//===========================================================================

// Proto converts the legal person to its protocol buffer message.
func (p LegalPerson) Proto() (*pb.LegalPerson, error) {
	// A name with nothing in it is left unset.
	var name *pb.LegalPersonName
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

	return &pb.LegalPerson{
		Name:                   name,
		GeographicAddresses:    addresses,
		NationalIdentification: identification,
		CustomerIdentification: p.CustomerIdentification,
		CountryOfRegistration:  p.CountryOfRegistration,
	}, nil
}

// FromProto replaces the legal person with the contents of a protocol buffer message.
func (p *LegalPerson) FromProto(msg *pb.LegalPerson) error {
	if msg == nil {
		*p = LegalPerson{}
		return nil
	}

	var name LegalPersonName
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

	// Older messages have the identification in the deprecated customer_number.
	customer := msg.GetCustomerIdentification()
	//lint:ignore SA1019 read so that older messages keep their identification
	if number := msg.GetCustomerNumber(); number != "" {
		if customer != "" && customer != number {
			return fmt.Errorf("customerIdentification: %w: customer_identification and customer_number differ", ErrConflictingValues)
		}
		customer = number
	}

	*p = LegalPerson{
		Name:                   name,
		GeographicAddresses:    addresses,
		NationalIdentification: identification,
		CustomerIdentification: customer,
		CountryOfRegistration:  msg.GetCountryOfRegistration(),
	}
	return nil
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

// isEmpty reports whether there is no name of any kind.
func (n LegalPersonName) isEmpty() bool {
	return len(n.NameIdentifiers) == 0 && len(n.LocalNameIdentifiers) == 0 && len(n.PhoneticNameIdentifiers) == 0
}
