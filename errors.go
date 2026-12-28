package ivms

import "errors"

var (
	// ErrUnknownCode is returned when decoding a value that is not on an IVMS
	// 101.2023 code list.
	ErrUnknownCode = errors.New("unknown IVMS 101 code")

	// ErrInvalidDate is returned for a date that is not a real calendar day in
	// the YYYY-MM-DD format.
	ErrInvalidDate = errors.New("invalid IVMS 101 date")
)
