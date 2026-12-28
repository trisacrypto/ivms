package ivms

import (
	"encoding/json"
	"fmt"
)

// Person is an account holder that may take part in a travel rule transaction.
// It holds exactly one of a natural person or a legal person, and encoding or
// decoding any other combination returns [ErrInvalidPerson].
type Person struct {
	// An individual, set only if there is no legal person.
	NaturalPerson *NaturalPerson `json:"naturalPerson,omitempty" msgpack:"naturalPerson,omitempty"`

	// An entity that is not an individual, set only if there is no natural person.
	LegalPerson *LegalPerson `json:"legalPerson,omitempty" msgpack:"legalPerson,omitempty"`

	// The identifiers of the accounts used to process the transaction.
	// They are case sensitive.
	AccountNumbers []string `json:"accountNumber,omitempty" msgpack:"accountNumber,omitempty"`
}

// person has the fields of [Person] without its JSON methods, so that they can
// use the default encoding without calling themselves.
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
