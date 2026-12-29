package ivms

import "errors"

var (
	// ErrUnknownCode is returned when decoding or parsing a value that is not on
	// an IVMS 101.2023 code list.
	ErrUnknownCode = errors.New("unknown IVMS 101 code")

	// ErrInvalidDate is returned for a date that is not a real calendar day in
	// the YYYY-MM-DD format.
	ErrInvalidDate = errors.New("invalid IVMS 101 date")

	// ErrInvalidPerson is returned for a person that does not hold exactly one
	// of a natural person or a legal person.
	ErrInvalidPerson = errors.New("a person must be exactly one of a natural or legal person")

	// ErrConflictingValues is returned when converting a message or loading
	// legacy JSON that gives more than one value for a field that holds one.
	ErrConflictingValues = errors.New("conflicting IVMS 101 values")

	// ErrNoPerson is returned when converting a message that has account numbers
	// but no person to hold them.
	ErrNoPerson = errors.New("no person holds the account numbers")

	// ErrInvalidSequence is returned when converting an intermediary VASP whose
	// sequence cannot be represented, and reported for a transfer path whose
	// sequence numbers are not in order from zero.
	ErrInvalidSequence = errors.New("invalid intermediary VASP sequence")

	// ErrRequired is reported when a required value is not set.
	ErrRequired = errors.New("missing a required IVMS 101 value")

	// ErrPattern is reported for text that does not have the format of its type.
	ErrPattern = errors.New("malformed IVMS 101 text")

	// ErrTooLong is reported for text with more characters than its type allows.
	ErrTooLong = errors.New("IVMS 101 text is too long")

	// ErrTooFewItems is reported for a list with fewer items than it needs.
	ErrTooFewItems = errors.New("too few items in an IVMS 101 list")

	// ErrTooManyItems is reported for a list with more items than it allows.
	ErrTooManyItems = errors.New("too many items in an IVMS 101 list")

	// ErrDuplicateItem is reported for an item that is in a list more than once.
	ErrDuplicateItem = errors.New("duplicate item in an IVMS 101 list")

	// ErrOutOfRange is reported for a number outside the range of its type.
	ErrOutOfRange = errors.New("IVMS 101 number is out of range")

	// ErrOriginatorInformation is reported for an originator without the
	// information that IVMS 101 requires to identify them.
	ErrOriginatorInformation = errors.New("not enough information to identify the originator")

	// ErrUnknownCountry is reported for a country code that no country has.
	ErrUnknownCountry = errors.New("unknown IVMS 101 country code")

	// ErrDateNotPast is reported for a date that must be in the past and is not.
	ErrDateNotPast = errors.New("IVMS 101 date is not in the past")

	// ErrNoLegalName is reported for a person without a legal name among their
	// name identifiers.
	ErrNoLegalName = errors.New("an IVMS 101 person needs a legal name")

	// ErrUnknownAuthority is reported for a registration authority that is not on
	// the GLEIF Registration Authorities List.
	ErrUnknownAuthority = errors.New("unknown IVMS 101 registration authority")

	// ErrLegalPersonIdentification is reported for a national identification that
	// a legal person may not have.
	ErrLegalPersonIdentification = errors.New("invalid national identification of an IVMS 101 legal person")

	// ErrInvalidLEI is reported for a Legal Entity Identifier that is not valid.
	ErrInvalidLEI = errors.New("invalid IVMS 101 legal entity identifier")

	// ErrInvalidAddress is reported for an address that does not have exactly one
	// of the forms that IVMS 101 accepts.
	ErrInvalidAddress = errors.New("invalid IVMS 101 address")

	// ErrScanType is returned when scanning a database value that is not bytes, text, or NULL.
	ErrScanType = errors.New("cannot scan this type as IVMS 101 JSON")
)
