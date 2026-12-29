package ivms

import (
	"fmt"
	"math"

	"go.trisa.dev/ivms/pb"
)

// IdentityPayload is an IVMS 101 message: the identity information that VASPs
// exchange about a travel rule transaction.
type IdentityPayload struct {
	// The originator of the transfer.
	Originator Originator `json:"originator" msgpack:"originator"`

	// The beneficiary of the transfer.
	Beneficiary Beneficiary `json:"beneficiary" msgpack:"beneficiary"`

	// The VASP that initiates the transfer.
	OriginatingVASP *OriginatingVASP `json:"originatingVASP,omitempty" msgpack:"originatingVASP,omitempty"`

	// The VASP that receives the transfer.
	BeneficiaryVASP *BeneficiaryVASP `json:"beneficiaryVASP,omitempty" msgpack:"beneficiaryVASP,omitempty"`

	// The intermediary VASPs that pass the transfer along.
	TransferPath *TransferPath `json:"transferPath,omitempty" msgpack:"transferPath,omitempty"`

	// Data describing the contents of the payload.
	PayloadMetadata PayloadMetadata `json:"payloadMetadata" msgpack:"payloadMetadata"`
}

// Originator is the account holder who allows a transfer from an account or,
// where there is no account, the person that places the order with the
// originating VASP.
type Originator struct {
	// The persons who are the originator.
	OriginatorPersons []Person `json:"originatorPerson" msgpack:"originatorPerson,allownil"`
}

// Beneficiary is the person or legal arrangement identified by the originator as
// the receiver of a transfer.
type Beneficiary struct {
	// The persons who are the beneficiary.
	BeneficiaryPersons []Person `json:"beneficiaryPerson" msgpack:"beneficiaryPerson,allownil"`
}

// OriginatingVASP wraps the VASP that initiates a transfer on behalf of the
// originator.
type OriginatingVASP struct {
	// The originating VASP.
	OriginatingVASP Person `json:"originatingVASP" msgpack:"originatingVASP"`
}

// BeneficiaryVASP wraps the VASP that receives a transfer, directly or through
// an intermediary, and makes the funds available to the beneficiary.
type BeneficiaryVASP struct {
	// The beneficiary VASP.
	BeneficiaryVASP Person `json:"beneficiaryVASP" msgpack:"beneficiaryVASP"`
}

// IntermediaryVASP is a VASP in a serial chain that receives and retransmits a
// transfer, and its place in that chain.
type IntermediaryVASP struct {
	// The intermediary VASP.
	IntermediaryVASP Person `json:"intermediaryVASP" msgpack:"intermediaryVASP"`

	// The position of the VASP in the chain, starting from zero.
	Sequence int64 `json:"sequence" msgpack:"sequence"`
}

// TransferPath is the chain of intermediary VASPs between the originating VASP
// and the beneficiary VASP.
type TransferPath struct {
	// The intermediary VASPs and their positions.
	TransferPath []IntermediaryVASP `json:"transferPath,omitempty" msgpack:"transferPath,omitempty"`
}

// PayloadMetadata describes the contents of a payload.
type PayloadMetadata struct {
	// The method used to write text from a national system of writing in Latin
	// script.
	TransliterationMethod TransliterationMethodCode `json:"transliterationMethod,omitempty" msgpack:"transliterationMethod,omitempty"`

	// The version of IVMS 101 that the payload complies with.
	PayloadVersion PayloadVersionCode `json:"payloadVersion" msgpack:"payloadVersion"`
}

//===========================================================================
// Protocol Buffers
//===========================================================================

// Proto converts the payload to its protocol buffer message. Parts with nothing
// in them are left unset, and an entirely empty payload gives an empty message.
func (p IdentityPayload) Proto() (*pb.IdentityPayload, error) {
	msg := &pb.IdentityPayload{}
	if p.isEmpty() {
		return msg, nil
	}

	var err error
	if len(p.Originator.OriginatorPersons) > 0 {
		if msg.Originator, err = p.Originator.Proto(); err != nil {
			return nil, fmt.Errorf("originator: %w", err)
		}
	}

	if len(p.Beneficiary.BeneficiaryPersons) > 0 {
		if msg.Beneficiary, err = p.Beneficiary.Proto(); err != nil {
			return nil, fmt.Errorf("beneficiary: %w", err)
		}
	}

	if p.OriginatingVASP != nil && !p.OriginatingVASP.OriginatingVASP.isEmpty() {
		if msg.OriginatingVasp, err = p.OriginatingVASP.Proto(); err != nil {
			return nil, fmt.Errorf("originatingVASP: %w", err)
		}
	}

	if p.BeneficiaryVASP != nil && !p.BeneficiaryVASP.BeneficiaryVASP.isEmpty() {
		if msg.BeneficiaryVasp, err = p.BeneficiaryVASP.Proto(); err != nil {
			return nil, fmt.Errorf("beneficiaryVASP: %w", err)
		}
	}

	if msg.TransferPath, err = optionalToProto("transferPath", p.TransferPath, TransferPath.Proto); err != nil {
		return nil, err
	}

	if msg.PayloadMetadata, err = p.PayloadMetadata.Proto(); err != nil {
		return nil, fmt.Errorf("payloadMetadata: %w", err)
	}

	return msg, nil
}

// FromProto replaces the payload with the contents of a protocol buffer message.
// A message with no payload version is read as [PayloadVersion101], and a VASP
// with nothing in it is left nil.
func (p *IdentityPayload) FromProto(msg *pb.IdentityPayload) error {
	if msg == nil {
		*p = IdentityPayload{}
		return nil
	}

	var decoded IdentityPayload
	if err := decoded.Originator.FromProto(msg.GetOriginator()); err != nil {
		return fmt.Errorf("originator: %w", err)
	}

	if err := decoded.Beneficiary.FromProto(msg.GetBeneficiary()); err != nil {
		return fmt.Errorf("beneficiary: %w", err)
	}

	originating, err := optionalFromProto("originatingVASP", msg.GetOriginatingVasp(), (*OriginatingVASP).FromProto)
	if err != nil {
		return err
	}
	if originating != nil && !originating.OriginatingVASP.isEmpty() {
		decoded.OriginatingVASP = originating
	}

	beneficiary, err := optionalFromProto("beneficiaryVASP", msg.GetBeneficiaryVasp(), (*BeneficiaryVASP).FromProto)
	if err != nil {
		return err
	}
	if beneficiary != nil && !beneficiary.BeneficiaryVASP.isEmpty() {
		decoded.BeneficiaryVASP = beneficiary
	}

	if decoded.TransferPath, err = optionalFromProto("transferPath", msg.GetTransferPath(), (*TransferPath).FromProto); err != nil {
		return err
	}

	// Messages written before payloadVersion existed may have no metadata at all,
	// so an empty one is converted to pick up the default version.
	metadata := msg.GetPayloadMetadata()
	if metadata == nil {
		metadata = &pb.PayloadMetadata{}
	}
	if err := decoded.PayloadMetadata.FromProto(metadata); err != nil {
		return fmt.Errorf("payloadMetadata: %w", err)
	}

	*p = decoded
	return nil
}

// isEmpty reports whether nothing in the payload is set.
func (p IdentityPayload) isEmpty() bool {
	return len(p.Originator.OriginatorPersons) == 0 &&
		len(p.Beneficiary.BeneficiaryPersons) == 0 &&
		p.OriginatingVASP == nil &&
		p.BeneficiaryVASP == nil &&
		p.TransferPath == nil &&
		p.PayloadMetadata == PayloadMetadata{}
}

// Proto converts the originator to its protocol buffer message. Account numbers
// are written on each person.
func (o Originator) Proto() (*pb.Originator, error) {
	persons, err := sliceToProto("originatorPerson", o.OriginatorPersons, Person.Proto)
	if err != nil {
		return nil, err
	}
	return &pb.Originator{OriginatorPersons: persons}, nil
}

// FromProto replaces the originator with the contents of a protocol buffer
// message. Account numbers on the originator itself are moved to the first
// person, and it returns [ErrNoPerson] if there is no person to hold them.
func (o *Originator) FromProto(msg *pb.Originator) error {
	if msg == nil {
		*o = Originator{}
		return nil
	}

	persons, err := sliceFromProto("originatorPerson", msg.GetOriginatorPersons(), (*Person).FromProto)
	if err != nil {
		return err
	}
	if err := moveAccountNumbers(persons, msg.GetAccountNumbers()); err != nil {
		return err
	}

	*o = Originator{OriginatorPersons: persons}
	return nil
}

// Proto converts the beneficiary to its protocol buffer message. Account numbers
// are written on each person.
func (b Beneficiary) Proto() (*pb.Beneficiary, error) {
	persons, err := sliceToProto("beneficiaryPerson", b.BeneficiaryPersons, Person.Proto)
	if err != nil {
		return nil, err
	}
	return &pb.Beneficiary{BeneficiaryPersons: persons}, nil
}

// FromProto replaces the beneficiary with the contents of a protocol buffer
// message. It treats account numbers as [Originator.FromProto] does.
func (b *Beneficiary) FromProto(msg *pb.Beneficiary) error {
	if msg == nil {
		*b = Beneficiary{}
		return nil
	}

	persons, err := sliceFromProto("beneficiaryPerson", msg.GetBeneficiaryPersons(), (*Person).FromProto)
	if err != nil {
		return err
	}
	if err := moveAccountNumbers(persons, msg.GetAccountNumbers()); err != nil {
		return err
	}

	*b = Beneficiary{BeneficiaryPersons: persons}
	return nil
}

// moveAccountNumbers adds the account numbers of a party to its first person,
// skipping any that one of the persons already has.
func moveAccountNumbers(persons []Person, numbers []string) error {
	if len(numbers) == 0 {
		return nil
	}
	if len(persons) == 0 {
		return fmt.Errorf("accountNumber: %w", ErrNoPerson)
	}

	held := make(map[string]bool)
	for _, person := range persons {
		for _, number := range person.AccountNumbers {
			held[number] = true
		}
	}

	for _, number := range numbers {
		if !held[number] {
			persons[0].AccountNumbers = append(persons[0].AccountNumbers, number)
			held[number] = true
		}
	}
	return nil
}

// Proto converts the originating VASP to its protocol buffer message.
func (v OriginatingVASP) Proto() (*pb.OriginatingVasp, error) {
	person, err := vaspToProto("originatingVASP", v.OriginatingVASP)
	if err != nil {
		return nil, err
	}
	return &pb.OriginatingVasp{OriginatingVasp: person}, nil
}

// FromProto replaces the originating VASP with the contents of a protocol buffer
// message.
func (v *OriginatingVASP) FromProto(msg *pb.OriginatingVasp) error {
	var person Person
	if err := person.FromProto(msg.GetOriginatingVasp()); err != nil {
		return fmt.Errorf("originatingVASP: %w", err)
	}

	*v = OriginatingVASP{OriginatingVASP: person}
	return nil
}

// Proto converts the beneficiary VASP to its protocol buffer message.
func (v BeneficiaryVASP) Proto() (*pb.BeneficiaryVasp, error) {
	person, err := vaspToProto("beneficiaryVASP", v.BeneficiaryVASP)
	if err != nil {
		return nil, err
	}
	return &pb.BeneficiaryVasp{BeneficiaryVasp: person}, nil
}

// FromProto replaces the beneficiary VASP with the contents of a protocol buffer
// message.
func (v *BeneficiaryVASP) FromProto(msg *pb.BeneficiaryVasp) error {
	var person Person
	if err := person.FromProto(msg.GetBeneficiaryVasp()); err != nil {
		return fmt.Errorf("beneficiaryVASP: %w", err)
	}

	*v = BeneficiaryVASP{BeneficiaryVASP: person}
	return nil
}

// vaspToProto converts the person of a VASP, leaving it unset if there is
// nothing in it.
func vaspToProto(field string, person Person) (*pb.Person, error) {
	if person.isEmpty() {
		return nil, nil
	}

	msg, err := person.Proto()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return msg, nil
}

// Proto converts the intermediary VASP to its protocol buffer message. It
// returns [ErrInvalidSequence] for a negative sequence, which the message cannot
// hold.
func (v IntermediaryVASP) Proto() (*pb.IntermediaryVasp, error) {
	if v.Sequence < 0 {
		return nil, fmt.Errorf("sequence: %w: %d is negative", ErrInvalidSequence, v.Sequence)
	}

	person, err := vaspToProto("intermediaryVASP", v.IntermediaryVASP)
	if err != nil {
		return nil, err
	}

	return &pb.IntermediaryVasp{IntermediaryVasp: person, Sequence: uint64(v.Sequence)}, nil
}

// FromProto replaces the intermediary VASP with the contents of a protocol
// buffer message. It returns [ErrInvalidSequence] for a sequence too large for
// an int64.
func (v *IntermediaryVASP) FromProto(msg *pb.IntermediaryVasp) error {
	if msg == nil {
		*v = IntermediaryVASP{}
		return nil
	}

	if msg.GetSequence() > math.MaxInt64 {
		return fmt.Errorf("sequence: %w: %d is too large", ErrInvalidSequence, msg.GetSequence())
	}

	var person Person
	if err := person.FromProto(msg.GetIntermediaryVasp()); err != nil {
		return fmt.Errorf("intermediaryVASP: %w", err)
	}

	*v = IntermediaryVASP{IntermediaryVASP: person, Sequence: int64(msg.GetSequence())}
	return nil
}

// Proto converts the transfer path to its protocol buffer message.
func (t TransferPath) Proto() (*pb.TransferPath, error) {
	path, err := sliceToProto("transferPath", t.TransferPath, IntermediaryVASP.Proto)
	if err != nil {
		return nil, err
	}
	return &pb.TransferPath{TransferPath: path}, nil
}

// FromProto replaces the transfer path with the contents of a protocol buffer
// message.
func (t *TransferPath) FromProto(msg *pb.TransferPath) error {
	if msg == nil {
		*t = TransferPath{}
		return nil
	}

	path, err := sliceFromProto("transferPath", msg.GetTransferPath(), (*IntermediaryVASP).FromProto)
	if err != nil {
		return err
	}

	*t = TransferPath{TransferPath: path}
	return nil
}

// Proto converts the metadata to its protocol buffer message. The payload
// version is required.
func (m PayloadMetadata) Proto() (*pb.PayloadMetadata, error) {
	version, err := codeToProto(m.PayloadVersion, payloadVersionEnums)
	if err != nil {
		return nil, fmt.Errorf("payloadVersion: %w", err)
	}

	msg := &pb.PayloadMetadata{PayloadVersion: version}
	if m.TransliterationMethod != "" {
		method, err := codeToProto(m.TransliterationMethod, transliterationMethodEnums)
		if err != nil {
			return nil, fmt.Errorf("transliterationMethod: %w", err)
		}
		msg.TransliterationMethod = []pb.TransliterationMethodCode{method}
	}

	return msg, nil
}

// FromProto replaces the metadata with the contents of a protocol buffer
// message. An unspecified payload version is read as [PayloadVersion101]. It
// returns [ErrConflictingValues] for two or more transliteration methods, since
// IVMS 101.2023 allows one.
func (m *PayloadMetadata) FromProto(msg *pb.PayloadMetadata) error {
	if msg == nil {
		*m = PayloadMetadata{}
		return nil
	}

	decoded := PayloadMetadata{PayloadVersion: PayloadVersion101}
	if version := msg.GetPayloadVersion(); version != pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_UNSPECIFIED {
		code, err := codeFromProto(version, payloadVersionEnums)
		if err != nil {
			return fmt.Errorf("payloadVersion: %w", err)
		}
		decoded.PayloadVersion = code
	}

	switch methods := msg.GetTransliterationMethod(); len(methods) {
	case 0:
	case 1:
		code, err := codeFromProto(methods[0], transliterationMethodEnums)
		if err != nil {
			return fmt.Errorf("transliterationMethod: %w", err)
		}
		decoded.TransliterationMethod = code
	default:
		return fmt.Errorf("transliterationMethod: %w: %d methods given", ErrConflictingValues, len(methods))
	}

	*m = decoded
	return nil
}
