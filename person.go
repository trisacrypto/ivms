package ivms

import (
	"encoding/json"
	"fmt"

	"github.com/tinylib/msgp/msgp"
	"go.trisa.dev/ivms/pb"
)

// Person is an account holder that may take part in a travel rule transaction.
// It holds exactly one of a natural person or a legal person, and encoding or
// decoding any other combination, as JSON or MsgPack, returns
// [ErrInvalidPerson].
type Person struct {
	// An individual, set only if there is no legal person.
	NaturalPerson *NaturalPerson `json:"naturalPerson,omitempty" msgpack:"naturalPerson,omitempty"`

	// An entity that is not an individual, set only if there is no natural person.
	LegalPerson *LegalPerson `json:"legalPerson,omitempty" msgpack:"legalPerson,omitempty"`

	// The identifiers of the accounts used to process the transaction.
	// They are case sensitive.
	AccountNumbers []string `json:"accountNumber,omitempty" msgpack:"accountNumber,omitempty"`
}

// IsZero reports whether nothing in the person is set: neither kind of person,
// and no account numbers.
func (p Person) IsZero() bool {
	return p.NaturalPerson == nil && p.LegalPerson == nil && len(p.AccountNumbers) == 0
}

//===========================================================================
// Validation
//===========================================================================

// Validate checks the person against the schema, returning [ValidationErrors]
// if it is not valid. It does not apply the extra requirements on originators.
func (p Person) Validate() error {
	var v validation
	switch {
	case p.NaturalPerson != nil && p.LegalPerson != nil:
		v.fail("", RuleOneOf, "cannot be both a natural and a legal person")
	case p.NaturalPerson == nil && p.LegalPerson == nil:
		v.fail("", RuleOneOf, "must be a natural or a legal person")
	}

	if p.NaturalPerson != nil {
		v.nested("naturalPerson", p.NaturalPerson)
	}
	if p.LegalPerson != nil {
		v.nested("legalPerson", p.LegalPerson)
	}

	for i, number := range p.AccountNumbers {
		// A number that is in the list may not be empty.
		path := indexPath("accountNumber", i)
		v.required(path, number != "")
		v.text(path, number, 512)
	}
	v.uniqueItems("accountNumber", p.AccountNumbers)

	return v.err()
}

// checkKind returns [ErrInvalidPerson] unless exactly one of the natural and
// legal person is set.
func (p Person) checkKind() error {
	switch {
	case p.NaturalPerson != nil && p.LegalPerson != nil:
		return fmt.Errorf("%w: both are set", ErrInvalidPerson)
	case p.NaturalPerson == nil && p.LegalPerson == nil:
		return fmt.Errorf("%w: neither is set", ErrInvalidPerson)
	default:
		return nil
	}
}

//===========================================================================
// JSON and MsgPack Serialization
//===========================================================================

// person has the fields of [Person] without its methods, so that they can use
// the default JSON encoding, and the generated MsgPack methods of this type,
// without calling themselves.
type person Person

// MarshalJSON encodes the person, checking that it is exactly one kind.
func (p Person) MarshalJSON() ([]byte, error) {
	if err := p.checkKind(); err != nil {
		return nil, err
	}
	return json.Marshal(person(p))
}

// UnmarshalJSON decodes a person, checking that it is exactly one kind. It
// replaces every field, and leaves the person unchanged on an error or a JSON
// null.
func (p *Person) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var decoded person
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if err := Person(decoded).checkKind(); err != nil {
		return err
	}

	*p = Person(decoded)
	return nil
}

// MarshalMsg appends the person to b as MsgPack, checking that it is exactly one
// kind.
func (p Person) MarshalMsg(b []byte) ([]byte, error) {
	if err := p.checkKind(); err != nil {
		return b, err
	}
	encoded := person(p)
	return encoded.MarshalMsg(b)
}

// UnmarshalMsg decodes a person from the start of b and returns the bytes that
// follow it. It treats the person as [Person.UnmarshalJSON] does.
func (p *Person) UnmarshalMsg(b []byte) ([]byte, error) {
	if msgp.IsNil(b) {
		return msgp.ReadNilBytes(b)
	}

	var decoded person
	rest, err := decoded.UnmarshalMsg(b)
	if err != nil {
		return rest, err
	}
	if err := Person(decoded).checkKind(); err != nil {
		return rest, err
	}

	*p = Person(decoded)
	return rest, nil
}

// EncodeMsg writes the person to a MsgPack stream, checking that it is exactly
// one kind.
func (p Person) EncodeMsg(w *msgp.Writer) error {
	if err := p.checkKind(); err != nil {
		return err
	}
	encoded := person(p)
	return encoded.EncodeMsg(w)
}

// DecodeMsg reads a person from a MsgPack stream. It treats the person as
// [Person.UnmarshalJSON] does.
func (p *Person) DecodeMsg(r *msgp.Reader) error {
	if r.IsNil() {
		return r.ReadNil()
	}

	var decoded person
	if err := decoded.DecodeMsg(r); err != nil {
		return err
	}
	if err := Person(decoded).checkKind(); err != nil {
		return err
	}

	*p = Person(decoded)
	return nil
}

// Msgsize estimates the size of the person as MsgPack.
func (p Person) Msgsize() int {
	encoded := person(p)
	return encoded.Msgsize()
}

//===========================================================================
// Protocol Buffers
//===========================================================================

// Proto converts the person to its protocol buffer message. A person with
// neither a natural nor a legal person gives a message with neither, but one
// with both returns [ErrInvalidPerson].
func (p Person) Proto() (*pb.Person, error) {
	msg := &pb.Person{AccountNumbers: append([]string(nil), p.AccountNumbers...)}

	switch {
	case p.NaturalPerson != nil && p.LegalPerson != nil:
		return nil, p.checkKind()
	case p.NaturalPerson != nil:
		natural, err := p.NaturalPerson.Proto()
		if err != nil {
			return nil, fmt.Errorf("naturalPerson: %w", err)
		}
		msg.Person = &pb.Person_NaturalPerson{NaturalPerson: natural}
	case p.LegalPerson != nil:
		legal, err := p.LegalPerson.Proto()
		if err != nil {
			return nil, fmt.Errorf("legalPerson: %w", err)
		}
		msg.Person = &pb.Person_LegalPerson{LegalPerson: legal}
	}

	return msg, nil
}

// FromProto replaces the person with the contents of a protocol buffer message.
// A message with neither kind gives a person that cannot be encoded as JSON or
// MsgPack.
func (p *Person) FromProto(msg *pb.Person) error {
	if msg == nil {
		*p = Person{}
		return nil
	}

	decoded := Person{AccountNumbers: append([]string(nil), msg.GetAccountNumbers()...)}

	// The oneof may name a kind without a message, which is an empty person.
	switch kind := msg.GetPerson().(type) {
	case *pb.Person_NaturalPerson:
		decoded.NaturalPerson = &NaturalPerson{}
		if err := decoded.NaturalPerson.FromProto(kind.NaturalPerson); err != nil {
			return fmt.Errorf("naturalPerson: %w", err)
		}
	case *pb.Person_LegalPerson:
		decoded.LegalPerson = &LegalPerson{}
		if err := decoded.LegalPerson.FromProto(kind.LegalPerson); err != nil {
			return fmt.Errorf("legalPerson: %w", err)
		}
	}

	*p = decoded
	return nil
}
