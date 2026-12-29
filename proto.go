package ivms

import "fmt"

// Conversion to and from the protocol buffers in the pb package. Each type has
// a Proto method, which builds its message, and a FromProto method, which
// replaces every field with the contents of a message. A nil message gives the
// zero value, and the receiver is left unchanged on an error. Errors name the
// field that could not be converted, using the names of the JSON schema.
//
// An enum value that is missing from the table of its code list has no IVMS
// 101.2023 code: the zero value of the legal person name type and address type
// enums, which is named MISC but is not on either list, and the unspecified
// payload version.

// sliceToProto converts each item of a list, returning a nil slice for an empty
// list so that the repeated field stays unset.
func sliceToProto[T, M any](field string, items []T, convert func(T) (M, error)) ([]M, error) {
	if len(items) == 0 {
		return nil, nil
	}

	msgs := make([]M, len(items))
	for i, item := range items {
		msg, err := convert(item)
		if err != nil {
			return nil, fmt.Errorf("%s[%d]: %w", field, i, err)
		}
		msgs[i] = msg
	}
	return msgs, nil
}

// sliceFromProto converts each message of a repeated field, returning a nil
// slice for an unset field.
func sliceFromProto[T, M any](field string, msgs []M, convert func(*T, M) error) ([]T, error) {
	if len(msgs) == 0 {
		return nil, nil
	}

	items := make([]T, len(msgs))
	for i, msg := range msgs {
		if err := convert(&items[i], msg); err != nil {
			return nil, fmt.Errorf("%s[%d]: %w", field, i, err)
		}
	}
	return items, nil
}

// optionalToProto converts an optional value, returning a nil message if it is
// not set.
func optionalToProto[T, M any](field string, value *T, convert func(T) (*M, error)) (*M, error) {
	if value == nil {
		return nil, nil
	}

	msg, err := convert(*value)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return msg, nil
}

// optionalFromProto converts an optional message, returning nil if it is not
// set.
func optionalFromProto[T, M any](field string, msg *M, convert func(*T, *M) error) (*T, error) {
	if msg == nil {
		return nil, nil
	}

	value := new(T)
	if err := convert(value, msg); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return value, nil
}

// codeToProto looks a code up in its table, returning [ErrUnknownCode] if it is
// not there. An empty code is not there, so callers with an optional field must
// skip it.
func codeToProto[C ~string, E ~int32](code C, enums map[C]E) (E, error) {
	enum, ok := enums[code]
	if !ok {
		return 0, fmt.Errorf("%w: %q is not a %T", ErrUnknownCode, code, code)
	}
	return enum, nil
}

// codeFromProto finds the code of an enum value, returning [ErrUnknownCode] if
// no code maps to it.
func codeFromProto[C ~string, E ~int32](enum E, enums map[C]E) (C, error) {
	for code, value := range enums {
		if value == enum {
			return code, nil
		}
	}
	return "", fmt.Errorf("%w: %T value %v has no code", ErrUnknownCode, enum, enum)
}
