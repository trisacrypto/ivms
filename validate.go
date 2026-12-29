package ivms

import (
	"errors"
	"fmt"
	"strings"
)

// Validator is implemented by the types that can check themselves against the
// rules of IVMS 101.2023.
type Validator interface {
	// Validate checks the value and everything nested in it. It returns nil if
	// the value is valid, and otherwise [ValidationErrors] with every failure.
	Validate() error
}

//===========================================================================
// Rules
//===========================================================================

// Rule identifies the rule of IVMS 101.2023 that a value broke. A rule is a
// JSON schema keyword or, for a numbered constraint of the standard, its code.
type Rule string

const (
	// RuleRequired is a value that must be set.
	RuleRequired Rule = "required"

	// RulePattern is the format of a text type.
	RulePattern Rule = "pattern"

	// RuleMaxLength is the most characters that text may have.
	RuleMaxLength Rule = "maxLength"

	// RuleCode is membership of a code list.
	RuleCode Rule = "enum"

	// RuleDate is a date that can be written as YYYY-MM-DD.
	RuleDate Rule = "date"

	// RuleMinItems is the fewest items that a list may have.
	RuleMinItems Rule = "minItems"

	// RuleMaxItems is the most items that a list may have.
	RuleMaxItems Rule = "maxItems"

	// RuleUniqueItems is that no item is in a list more than once.
	RuleUniqueItems Rule = "uniqueItems"

	// RuleRange is the smallest and largest value of a number.
	RuleRange Rule = "range"

	// RuleOneOf is that a person is exactly one of a natural or legal person.
	RuleOneOf Rule = "oneOf"

	// RuleC1 is OriginatorInformationNaturalPerson: a natural person originator
	// needs an address, an identification, or a date and place of birth.
	RuleC1 Rule = "C1"

	// RuleC4 is OriginatorInformationLegalPerson: a legal person originator
	// needs an address or an identification.
	RuleC4 Rule = "C4"

	// RuleC8 is ValidAddress: an address needs address lines, or a street name
	// with a building name or number.
	RuleC8 Rule = "C8"
)

// ruleErrors maps each rule to the error that [errors.Is] matches for it.
var ruleErrors = map[Rule]error{
	RuleRequired:    ErrRequired,
	RulePattern:     ErrPattern,
	RuleMaxLength:   ErrTooLong,
	RuleCode:        ErrUnknownCode,
	RuleDate:        ErrInvalidDate,
	RuleMinItems:    ErrTooFewItems,
	RuleMaxItems:    ErrTooManyItems,
	RuleUniqueItems: ErrDuplicateItem,
	RuleRange:       ErrOutOfRange,
	RuleOneOf:       ErrInvalidPerson,
	RuleC1:          ErrOriginatorInformation,
	RuleC4:          ErrOriginatorInformation,
	RuleC8:          ErrInvalidAddress,
}

//===========================================================================
// Errors
//===========================================================================

// FieldError is one rule that one value broke.
type FieldError struct {
	// Where the value is, from the value that was validated, using the names of
	// the JSON schema, such as "originator.originatorPerson[0]". It is empty for
	// the validated value itself.
	Path string

	// The rule that the value broke.
	Rule Rule

	// What is wrong, for people to read.
	Message string
}

// Error describes the failure with its path and rule.
func (e *FieldError) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("%s (%s)", e.Message, e.Rule)
	}
	return fmt.Sprintf("%s: %s (%s)", e.Path, e.Message, e.Rule)
}

// Unwrap returns the error for the rule, such as [ErrRequired].
func (e *FieldError) Unwrap() error {
	return ruleErrors[e.Rule]
}

// ValidationErrors is every failure found by a [Validator]. Use [errors.Is] to
// test for a kind of failure, or range over it to see each one.
type ValidationErrors []*FieldError

// Error describes every failure on one line.
func (e ValidationErrors) Error() string {
	messages := make([]string, 0, len(e))
	for _, err := range e {
		messages = append(messages, err.Error())
	}
	return "invalid IVMS 101 value: " + strings.Join(messages, "; ")
}

// Unwrap returns the failures, so that [errors.Is] and [errors.As] search each
// of them.
func (e ValidationErrors) Unwrap() []error {
	errs := make([]error, 0, len(e))
	for _, err := range e {
		errs = append(errs, err)
	}
	return errs
}

//===========================================================================
// Collecting Errors
//===========================================================================

// validation collects the failures found while validating one value.
// Its zero value is ready to use.
type validation struct {
	errs ValidationErrors
}

// fail records that the value at path broke a rule. The message is formatted as
// by [fmt.Sprintf].
func (v *validation) fail(path string, rule Rule, format string, args ...any) {
	v.errs = append(v.errs, &FieldError{Path: path, Rule: rule, Message: fmt.Sprintf(format, args...)})
}

// nested validates the value at path and records its failures under that path.
func (v *validation) nested(path string, value Validator) {
	// A Validator only returns ValidationErrors or nil.
	errs, _ := errors.AsType[ValidationErrors](value.Validate())
	for _, err := range errs {
		v.errs = append(v.errs, &FieldError{Path: joinPath(path, err.Path), Rule: err.Rule, Message: err.Message})
	}
}

// err returns the collected failures, or nil if there are none.
func (v *validation) err() error {
	// Returning an empty list would give an error that is not nil.
	if len(v.errs) == 0 {
		return nil
	}
	return v.errs
}

// joinPath puts a path below a parent path. Either may be empty, and a child
// that starts with an index follows its parent without a dot.
func joinPath(parent, child string) string {
	switch {
	case parent == "":
		return child
	case child == "":
		return parent
	case strings.HasPrefix(child, "["):
		return parent + child
	default:
		return parent + "." + child
	}
}

// indexPath is the path of one item in a list.
func indexPath(list string, i int) string {
	return fmt.Sprintf("%s[%d]", list, i)
}
