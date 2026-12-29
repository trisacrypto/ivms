package ivms

import "strings"

// Helpers for reading the names of a person and for wrapping a natural or legal
// person in a [Person].

// Names returns the full names of the person: the name identifiers, then the
// local ones, then the phonetic ones, each in the order they are listed. A full
// name is the secondary identifier followed by the primary identifier, with one
// space between them. It returns nil if the person has no names.
func (p NaturalPerson) Names() []string {
	n := len(p.Name.NameIdentifiers) + len(p.Name.LocalNameIdentifiers) + len(p.Name.PhoneticNameIdentifiers)
	if n == 0 {
		return nil
	}

	names := make([]string, 0, n)
	for _, id := range p.Name.NameIdentifiers {
		names = append(names, fullName(id.PrimaryIdentifier, id.SecondaryIdentifier))
	}
	for _, id := range p.Name.LocalNameIdentifiers {
		names = append(names, fullName(id.PrimaryIdentifier, id.SecondaryIdentifier))
	}
	for _, id := range p.Name.PhoneticNameIdentifiers {
		names = append(names, fullName(id.PrimaryIdentifier, id.SecondaryIdentifier))
	}
	return names
}

// Names returns the names of the legal person: the name identifiers, then the
// local ones, then the phonetic ones, each in the order they are listed. It
// returns nil if the legal person has no names.
func (p LegalPerson) Names() []string {
	n := len(p.Name.NameIdentifiers) + len(p.Name.LocalNameIdentifiers) + len(p.Name.PhoneticNameIdentifiers)
	if n == 0 {
		return nil
	}

	names := make([]string, 0, n)
	for _, id := range p.Name.NameIdentifiers {
		names = append(names, id.LegalPersonName)
	}
	for _, id := range p.Name.LocalNameIdentifiers {
		names = append(names, id.LegalPersonName)
	}
	for _, id := range p.Name.PhoneticNameIdentifiers {
		names = append(names, id.LegalPersonName)
	}
	return names
}

// Person returns a [Person] that holds p itself, not a copy, and has no account
// numbers.
func (p *NaturalPerson) Person() Person {
	return Person{NaturalPerson: p}
}

// Person returns a [Person] that holds p itself, not a copy, and has no account
// numbers.
func (p *LegalPerson) Person() Person {
	return Person{LegalPerson: p}
}

// fullName joins the two parts of a natural person's name, either of which may
// be empty, with a single space. Space around each part is removed.
func fullName(primary, secondary string) string {
	// The outer trim drops the joining space when one part is empty.
	return strings.TrimSpace(strings.TrimSpace(secondary) + " " + strings.TrimSpace(primary))
}
