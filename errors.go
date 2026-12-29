package ivms

import "errors"

var (
	// ErrUnknownCode is returned when decoding a value that is not on an IVMS
	// 101.2023 code list.
	ErrUnknownCode = errors.New("unknown IVMS 101 code")

	// ErrInvalidDate is returned for a date that is not a real calendar day in
	// the YYYY-MM-DD format.
	ErrInvalidDate = errors.New("invalid IVMS 101 date")

	// ErrInvalidPerson is returned for a person that does not hold exactly one
	// of a natural person or a legal person.
	ErrInvalidPerson = errors.New("a person must be exactly one of a natural or legal person")

	// ErrConflictingValues is returned when converting a message that gives more
	// than one value for a field that holds one.
	ErrConflictingValues = errors.New("conflicting IVMS 101 values")

	// ErrNoPerson is returned when converting a message that has account numbers
	// but no person to hold them.
	ErrNoPerson = errors.New("no person holds the account numbers")

	// ErrInvalidSequence is returned when converting an intermediary VASP whose
	// sequence cannot be represented.
	ErrInvalidSequence = errors.New("invalid intermediary VASP sequence")
)
