package ivms

import "errors"

var (
	// ErrUnknownCode is returned when decoding a value that is not on an IVMS
	// 101.2023 code list.
	ErrUnknownCode = errors.New("unknown IVMS 101 code")
)
