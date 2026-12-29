package ivms

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The MsgPack generator also reads test files, and these types need no methods.
//
//msgp:ignore failure validationCase

// failure is the path and rule of an expected [FieldError].
type failure struct {
	path string
	rule Rule
}

// validationCase changes a valid value and lists what should then be wrong with
// it. A case with no failures should be valid.
type validationCase[T Validator] struct {
	name     string
	change   func(*T)
	failures []failure
}

// commentRules are the rules that the schema only describes in its comments, so
// the schema accepts values that break them.
var commentRules = []Rule{RuleC2, RuleC3, RuleC5, RuleC6, RuleC7, RuleC9, RuleC10, RuleC11, RuleC12}

// brokeKeywords reports whether a validation error has a failure of a rule that
// the schema states with its keywords, so that the schema must also reject the
// value.
func brokeKeywords(err error) bool {
	errs, _ := errors.AsType[ValidationErrors](err)
	return slices.ContainsFunc(errs, func(e *FieldError) bool {
		// C4 is only in part stated by the keywords.
		return !slices.Contains(commentRules, e.Rule) && e.Message != otherAddressMessage
	})
}

// testValidate runs each case on a new valid value. If the schema definition is
// given, it also checks that the schema agrees on whether the value is valid,
// apart from the [commentRules].
func testValidate[T Validator](t *testing.T, definition string, valid func() T, cases []validationCase[T]) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value := valid()
			if tc.change != nil {
				tc.change(&value)
			}

			err := value.Validate()
			requireFailures(t, err, tc.failures...)

			// The schema cannot check a value that has no JSON form.
			if _, encodeErr := json.Marshal(value); encodeErr != nil {
				require.Error(t, err, "a value that cannot be encoded should be invalid")
			} else if definition != "" {
				schemaErr := validateSchema(t, definition, value)
				require.Equal(t, !brokeKeywords(err), schemaErr == nil, "the schema should agree: %v", schemaErr)
			}
		})
	}
}

// requireFailures checks the path and rule of every failure in a validation
// error.
func requireFailures(t *testing.T, err error, expected ...failure) {
	t.Helper()

	if len(expected) == 0 {
		require.NoError(t, err, "the value should be valid")
		return
	}

	errs, ok := errors.AsType[ValidationErrors](err)
	require.True(t, ok, "an invalid value should give validation errors, not %v", err)

	actual := make([]failure, 0, len(errs))
	for _, e := range errs {
		actual = append(actual, failure{e.Path, e.Rule})
	}
	require.ElementsMatch(t, expected, actual, "every broken rule should be reported once: %v", err)
}

// textCases checks a text field of up to limit printable ASCII characters.
func textCases[T Validator](field string, limit int, set func(*T, string)) []validationCase[T] {
	return []validationCase[T]{
		{
			name:   field + " at its limit",
			change: func(value *T) { set(value, strings.Repeat("~", limit)) },
		},
		{
			name:     field + " too long",
			change:   func(value *T) { set(value, strings.Repeat("a", limit+1)) },
			failures: []failure{{field, RuleMaxLength}},
		},
		{
			name:     field + " not ASCII",
			change:   func(value *T) { set(value, "Zürich") },
			failures: []failure{{field, RulePattern}},
		},
		{
			name:     field + " with a control character",
			change:   func(value *T) { set(value, "a\tb") },
			failures: []failure{{field, RulePattern}},
		},
	}
}

// localTextCases checks a text field of up to limit characters of any script.
func localTextCases[T Validator](field string, limit int, set func(*T, string)) []validationCase[T] {
	return []validationCase[T]{
		{
			name:   field + " at its limit",
			change: func(value *T) { set(value, strings.Repeat("字", limit)) },
		},
		{
			name:     field + " too long",
			change:   func(value *T) { set(value, strings.Repeat("字", limit+1)) },
			failures: []failure{{field, RuleMaxLength}},
		},
	}
}

// validatorFunc lets a test validate with any function.
type validatorFunc func() error

func (f validatorFunc) Validate() error {
	return f()
}

func TestFieldError(t *testing.T) {
	testCases := []struct {
		name     string
		err      *FieldError
		expected string
	}{
		{
			name:     "with a path",
			err:      &FieldError{Path: "name.nameIdentifier[1]", Rule: RuleRequired, Message: "is required"},
			expected: "name.nameIdentifier[1]: is required (required)",
		},
		{
			name:     "without a path",
			err:      &FieldError{Rule: RuleOneOf, Message: "neither is set"},
			expected: "neither is set (oneOf)",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.EqualError(t, tc.err, tc.expected, "the message should give the path, problem, and rule")
		})
	}
}

func TestRuleErrors(t *testing.T) {
	testCases := []struct {
		rule     Rule
		expected error
	}{
		{RuleRequired, ErrRequired},
		{RulePattern, ErrPattern},
		{RuleMaxLength, ErrTooLong},
		{RuleCode, ErrUnknownCode},
		{RuleDate, ErrInvalidDate},
		{RuleMinItems, ErrTooFewItems},
		{RuleMaxItems, ErrTooManyItems},
		{RuleUniqueItems, ErrDuplicateItem},
		{RuleRange, ErrOutOfRange},
		{RuleOneOf, ErrInvalidPerson},
		{RuleC1, ErrOriginatorInformation},
		{RuleC2, ErrDateNotPast},
		{RuleC3, ErrUnknownCountry},
		{RuleC4, ErrOriginatorInformation},
		{RuleC5, ErrNoLegalName},
		{RuleC6, ErrNoLegalName},
		{RuleC7, ErrLegalPersonIdentification},
		{RuleC8, ErrInvalidAddress},
		{RuleC9, ErrLegalPersonIdentification},
		{RuleC10, ErrUnknownAuthority},
		{RuleC11, ErrInvalidLEI},
		{RuleC12, ErrInvalidSequence},
	}

	require.Len(t, ruleErrors, len(testCases), "every rule with an error should be tested")
	for _, tc := range testCases {
		t.Run(string(tc.rule), func(t *testing.T) {
			require.ErrorIs(t, &FieldError{Rule: tc.rule}, tc.expected, "the rule should match its error")
		})
	}
}

func TestValidationErrors(t *testing.T) {
	first := &FieldError{Path: "country", Rule: RuleRequired, Message: "is required"}
	second := &FieldError{Path: "postcode", Rule: RulePattern, Message: "is not printable"}
	var err error = ValidationErrors{first, second}

	require.EqualError(t, err, "invalid IVMS 101 value: country: is required (required); postcode: is not printable (pattern)", "every failure should be described")
	require.ErrorIs(t, err, ErrRequired, "the first failure should match")
	require.ErrorIs(t, err, ErrPattern, "a later failure should match")
	require.NotErrorIs(t, err, ErrTooLong, "a rule that was not broken should not match")

	field, ok := errors.AsType[*FieldError](err)
	require.True(t, ok, "a field error should be found")
	require.Same(t, first, field, "the first failure should be found")
}

func TestValidation(t *testing.T) {
	t.Run("no failures", func(t *testing.T) {
		var v validation
		v.nested("name", validatorFunc(func() error { return nil }))

		// A nil ValidationErrors in an error would not be equal to nil.
		require.True(t, v.err() == nil, "a valid value should give a nil error")
	})

	t.Run("collects every failure", func(t *testing.T) {
		child := validatorFunc(func() error {
			var v validation
			v.fail("", RuleOneOf, "neither is set")
			v.fail("name", RuleRequired, "is required")
			return v.err()
		})
		parent := validatorFunc(func() error {
			var v validation
			v.nested(indexPath("originatorPerson", 1), child)
			return v.err()
		})

		var v validation
		v.fail("country", RuleMaxLength, "has more than %d characters", 2)
		v.nested("originator", parent)

		require.Equal(t, ValidationErrors{
			{Path: "country", Rule: RuleMaxLength, Message: "has more than 2 characters"},
			{Path: "originator.originatorPerson[1]", Rule: RuleOneOf, Message: "neither is set"},
			{Path: "originator.originatorPerson[1].name", Rule: RuleRequired, Message: "is required"},
		}, v.err(), "nested failures should be under their parent's path")
	})
}

func TestJoinPath(t *testing.T) {
	testCases := []struct {
		name     string
		parent   string
		child    string
		expected string
	}{
		{"no parent", "", "name", "name"},
		{"no child", "name", "", "name"},
		{"fields", "name", "nameIdentifier", "name.nameIdentifier"},
		{"index", "nameIdentifier", "[0]", "nameIdentifier[0]"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, joinPath(tc.parent, tc.child), "the paths should join")
		})
	}
}

func TestUniqueItems(t *testing.T) {
	var v validation
	v.uniqueItems("name", []string{"a", "b", "a", "a"})

	requireFailures(t, v.err(), failure{"name[2]", RuleUniqueItems}, failure{"name[3]", RuleUniqueItems})
	require.ErrorContains(t, v.err(), "name[3]: is the same as name[0]", "the first of the items should be named")
}
