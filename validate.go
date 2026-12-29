package ivms

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Validator is implemented by the types that can check themselves against the
// rules of IVMS 101.2023.
type Validator interface {
	// Validate checks the value and everything nested in it. It returns nil if
	// the value is valid, and otherwise [ValidationErrors] with every failure.
	Validate() error
}

// Every payload type is a [Validator].
var (
	_ Validator = IdentityPayload{}
	_ Validator = Originator{}
	_ Validator = Beneficiary{}
	_ Validator = OriginatingVASP{}
	_ Validator = BeneficiaryVASP{}
	_ Validator = IntermediaryVASP{}
	_ Validator = TransferPath{}
	_ Validator = PayloadMetadata{}
	_ Validator = Person{}
	_ Validator = NaturalPerson{}
	_ Validator = NaturalPersonName{}
	_ Validator = NaturalPersonNameID{}
	_ Validator = LocalNaturalPersonNameID{}
	_ Validator = LegalPerson{}
	_ Validator = LegalPersonName{}
	_ Validator = LegalPersonNameID{}
	_ Validator = LocalLegalPersonNameID{}
	_ Validator = Address{}
	_ Validator = NationalIdentification{}
	_ Validator = DateAndPlaceOfBirth{}
)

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

	// RuleC2 is DateInPast: a date of birth must be before the current date.
	RuleC2 Rule = "C2"

	// RuleC3 is ValidCountry: a country code must be assigned by ISO 3166-1. Some
	// fields also accept XX, for an unknown country.
	RuleC3 Rule = "C3"

	// RuleC4 is OriginatorInformationLegalPerson: a legal person originator
	// needs a geographic address or an identification.
	RuleC4 Rule = "C4"

	// RuleC5 is LegalNamePresentLegalPerson: a legal person needs a name of type
	// LEGL.
	RuleC5 Rule = "C5"

	// RuleC6 is LegalNamePresentNaturalPerson: a natural person needs a name of
	// type LEGL.
	RuleC6 Rule = "C6"

	// RuleC7 is ValidNationalIdentifierLegalPerson: a legal person is only
	// identified by some types of national identifier.
	RuleC7 Rule = "C7"

	// RuleC8 is ValidAddress: an address needs address lines, or a street name
	// with a building name or number.
	RuleC8 Rule = "C8"

	// RuleC9 is CompleteNationalIdentifierLegalPerson: the national identifier of
	// a legal person has no country of issue, and has a registration authority
	// unless it is an LEI.
	RuleC9 Rule = "C9"

	// RuleC10 is RegistrationAuthority: a registration authority must be on the
	// GLEIF Registration Authorities List.
	RuleC10 Rule = "C10"

	// RuleC11 is ValidLEI: the national identifier of a legal person that is an
	// LEI must have 20 characters with the check digits of ISO 17442.
	RuleC11 Rule = "C11"

	// RuleC12 is sequentialIntegrity: the sequence numbers of a transfer path
	// start at zero and have no gaps.
	RuleC12 Rule = "C12"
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
	RuleC2:          ErrDateNotPast,
	RuleC3:          ErrUnknownCountry,
	RuleC4:          ErrOriginatorInformation,
	RuleC5:          ErrNoLegalName,
	RuleC6:          ErrNoLegalName,
	RuleC7:          ErrLegalPersonIdentification,
	RuleC8:          ErrInvalidAddress,
	RuleC9:          ErrLegalPersonIdentification,
	RuleC10:         ErrUnknownAuthority,
	RuleC11:         ErrInvalidLEI,
	RuleC12:         ErrInvalidSequence,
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
// Checks
//===========================================================================

// The checks of values that are shared between types. Apart from required, each
// one accepts a value that is not set, so that optional values can be checked
// directly and required values are reported once.

// required records a failure if the value at path is not set.
func (v *validation) required(path string, set bool) {
	if !set {
		v.fail(path, RuleRequired, "is required")
	}
}

// text checks a value of the MaxNText types, which hold from one to limit
// printable ASCII characters.
func (v *validation) text(path, value string, limit int) {
	switch {
	case strings.ContainsFunc(value, func(r rune) bool { return r < ' ' || r > '~' }):
		v.fail(path, RulePattern, "must only have printable ASCII characters")
	case len(value) > limit:
		v.fail(path, RuleMaxLength, "has more than %d characters", limit)
	}
}

// localText checks a value of the LocalMax100Text type, which holds up to limit
// characters of any script.
func (v *validation) localText(path, value string, limit int) {
	if utf8.RuneCountInString(value) > limit {
		v.fail(path, RuleMaxLength, "has more than %d characters", limit)
	}
}

// countryCode checks the format of the CountryCode type and then the C3
// constraint, that valid accepts the code. The field decides which codes those
// are, with [ValidCountryCode] or [ValidCountryCodeOrXX].
func (v *validation) countryCode(path, value string, valid func(string) bool) {
	isUpper := func(c byte) bool { return c >= 'A' && c <= 'Z' }
	switch {
	case value == "":
	case len(value) != 2 || !isUpper(value[0]) || !isUpper(value[1]):
		v.fail(path, RulePattern, "must be two uppercase letters")
	case !valid(value):
		v.fail(path, RuleC3, "%q is not a country code", value)
	}
}

// code checks that a code is on its code list.
func (v *validation) code[T ~string](path string, value T, codes []T) {
	if value != "" && !slices.Contains(codes, value) {
		v.fail(path, RuleCode, "%q is not a %T", value, value)
	}
}

// legalName checks that a list of names has a legal name, which are the C5 and
// C6 constraints. An empty list is reported by its own check.
func (v *validation) legalName[T any](path string, rule Rule, names []T, isLegal func(T) bool) {
	if len(names) > 0 && !slices.ContainsFunc(names, isLegal) {
		v.fail(path, rule, "needs a name of type LEGL")
	}
}

// items validates each value of a list, and checks that none is repeated.
func (v *validation) items[T Validator](path string, list []T) {
	for i, item := range list {
		v.nested(indexPath(path, i), item)
	}
	v.uniqueItems(path, list)
}

// uniqueItems records a failure for each item of a list that repeats an earlier
// one. Items are the same if they encode to the same JSON, which is how the
// schema compares them.
func (v *validation) uniqueItems[T any](path string, items []T) {
	if len(items) < 2 {
		return
	}

	seen := make(map[string]int, len(items))
	for i, item := range items {
		// An item that cannot be encoded is invalid, and is reported as such by
		// its own checks.
		data, err := json.Marshal(item)
		if err != nil {
			continue
		}

		if first, ok := seen[string(data)]; ok {
			v.fail(indexPath(path, i), RuleUniqueItems, "is the same as %s", indexPath(path, first))
			continue
		}
		seen[string(data)] = i
	}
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
