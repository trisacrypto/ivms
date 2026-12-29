package ivms

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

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
		{RuleC4, ErrOriginatorInformation},
		{RuleC8, ErrInvalidAddress},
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
