package ivms

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tinylib/msgp/msgp"
	"go.trisa.dev/ivms/pb"
)

func TestPerson(t *testing.T) {
	natural, legal := fullNaturalPerson(), fullLegalPerson()
	accounts := []string{"10023909"}

	testCases := []struct {
		name   string
		person Person
	}{
		{
			name:   "natural person",
			person: Person{NaturalPerson: &natural, AccountNumbers: accounts},
		},
		{
			name:   "legal person",
			person: Person{LegalPerson: &legal, AccountNumbers: accounts},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, validateSchema(t, "person", tc.person), "the person should pass the schema")

			data, err := json.Marshal(tc.person)
			require.NoError(t, err, "the person should marshal")

			var decoded Person
			require.NoError(t, json.Unmarshal(data, &decoded), "the person should decode")
			require.Equal(t, tc.person, decoded, "decoding should restore the person")
		})
	}

	// No single person can have every field set, so the names are checked
	// across the two kinds.
	t.Run("field names", func(t *testing.T) {
		keys := append(jsonKeys(t, testCases[0].person), jsonKeys(t, testCases[1].person)...)
		slices.Sort(keys)
		require.ElementsMatch(t, []string{"naturalPerson", "legalPerson", "accountNumber"}, slices.Compact(keys), "the names should be the schema properties")
	})

	t.Run("omitted fields", func(t *testing.T) {
		require.Equal(t, []string{"legalPerson"}, jsonKeys(t, Person{LegalPerson: &legal}), "unset fields should be omitted")
	})
}

func TestPersonMarshalJSON(t *testing.T) {
	invalid := map[string]Person{
		"both":    {NaturalPerson: &NaturalPerson{}, LegalPerson: &LegalPerson{}},
		"neither": {AccountNumbers: []string{"10023909"}},
	}

	for name, value := range invalid {
		t.Run(name, func(t *testing.T) {
			_, err := json.Marshal(value)
			require.ErrorIs(t, err, ErrInvalidPerson, "the person should not marshal")

			// The method also applies to a person inside another value.
			_, err = json.Marshal([]*Person{&value})
			require.ErrorIs(t, err, ErrInvalidPerson, "a nested person should not marshal")
		})
	}
}

func TestPersonUnmarshalJSON(t *testing.T) {
	const legal = `{"legalPerson":{"name":{"nameIdentifier":[]}}}`

	t.Run("replaces every field", func(t *testing.T) {
		value := Person{NaturalPerson: &NaturalPerson{}, AccountNumbers: []string{"10023909"}}

		require.NoError(t, json.Unmarshal([]byte(legal), &value), "a legal person should decode")

		require.Nil(t, value.NaturalPerson, "the previous natural person should be removed")
		require.NotNil(t, value.LegalPerson, "the legal person should be set")
		require.Empty(t, value.AccountNumbers, "the previous accounts should be removed")
	})

	t.Run("null", func(t *testing.T) {
		value := Person{LegalPerson: &LegalPerson{}}
		require.NoError(t, json.Unmarshal([]byte(`null`), &value), "null should decode")
		require.NotNil(t, value.LegalPerson, "null should not change the person")
	})

	t.Run("invalid", func(t *testing.T) {
		testCases := []struct {
			name  string
			input string
			err   error
		}{
			{
				name:  "both",
				input: `{"naturalPerson":{},"legalPerson":{}}`,
				err:   ErrInvalidPerson,
			},
			{
				name:  "neither",
				input: `{"accountNumber":["10023909"]}`,
				err:   ErrInvalidPerson,
			},
			{
				name:  "null person",
				input: `{"naturalPerson":null}`,
				err:   ErrInvalidPerson,
			},
			{
				name:  "unknown code inside",
				input: `{"naturalPerson":{"name":{"nameIdentifier":[{"nameIdentifierType":"NOPE"}]}}}`,
				err:   ErrUnknownCode,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				value := Person{LegalPerson: &LegalPerson{}}
				require.ErrorIs(t, json.Unmarshal([]byte(tc.input), &value), tc.err, "decoding %s should fail", tc.input)
				require.Equal(t, Person{LegalPerson: &LegalPerson{}}, value, "a failed decode should not change the person")
			})
		}
	})
}

func TestPersonMsgPack(t *testing.T) {
	natural, legal := fullNaturalPerson(), fullLegalPerson()

	testCases := []struct {
		name   string
		person Person
	}{
		{
			name:   "neither kind",
			person: Person{AccountNumbers: []string{"10023909"}},
		},
		{
			name:   "both kinds",
			person: Person{NaturalPerson: &natural, LegalPerson: &legal},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.person.MarshalMsg(nil)
			require.ErrorIs(t, err, ErrInvalidPerson, "the person should not marshal")

			err = msgp.Encode(&bytes.Buffer{}, tc.person)
			require.ErrorIs(t, err, ErrInvalidPerson, "the person should not encode")

			// Encode the fields without the check, to get an invalid message.
			fields := person(tc.person)
			message, err := fields.MarshalMsg(nil)
			require.NoError(t, err, "the fields should marshal")

			original := Person{NaturalPerson: &natural}
			decoded := original

			_, err = decoded.UnmarshalMsg(message)
			require.ErrorIs(t, err, ErrInvalidPerson, "the message should not unmarshal")
			require.Equal(t, original, decoded, "a failed unmarshal should not change the person")

			err = msgp.Decode(bytes.NewReader(message), &decoded)
			require.ErrorIs(t, err, ErrInvalidPerson, "the message should not decode")
			require.Equal(t, original, decoded, "a failed decode should not change the person")
		})
	}

	t.Run("nil", func(t *testing.T) {
		original := Person{LegalPerson: &legal}
		decoded := original
		message := msgp.AppendNil(nil)

		rest, err := decoded.UnmarshalMsg(message)
		require.NoError(t, err, "a nil should unmarshal")
		require.Empty(t, rest, "the nil should be read")
		require.NoError(t, msgp.Decode(bytes.NewReader(message), &decoded), "a nil should decode")
		require.Equal(t, original, decoded, "a nil should not change the person")
	})

	t.Run("replaces every field", func(t *testing.T) {
		expected := Person{NaturalPerson: &natural}
		message, err := expected.MarshalMsg(nil)
		require.NoError(t, err, "the person should marshal")
		decoded := Person{LegalPerson: &legal, AccountNumbers: []string{"10023909"}}

		_, err = decoded.UnmarshalMsg(message)

		require.NoError(t, err, "the message should unmarshal")
		require.Equal(t, expected, decoded, "no earlier field should remain")
	})
}

func TestPersonProto(t *testing.T) {
	natural, legal := fullNaturalPerson(), fullLegalPerson()
	accounts := []string{"10023909"}

	t.Run("natural person", func(t *testing.T) {
		msg := &pb.Person{
			Person:         &pb.Person_NaturalPerson{NaturalPerson: must(natural.Proto())},
			AccountNumbers: accounts,
		}
		testConversion(t, Person{NaturalPerson: &natural, AccountNumbers: accounts}, msg)
	})

	t.Run("legal person", func(t *testing.T) {
		msg := &pb.Person{
			Person:         &pb.Person_LegalPerson{LegalPerson: must(legal.Proto())},
			AccountNumbers: accounts,
		}
		testConversion(t, Person{LegalPerson: &legal, AccountNumbers: accounts}, msg)
	})

	t.Run("neither", func(t *testing.T) {
		got, err := Person{}.Proto()
		require.NoError(t, err, "an empty person should convert")
		require.Equal(t, &pb.Person{}, got, "no field should be set")

		var back Person
		require.NoError(t, back.FromProto(got), "an empty message should convert")
		require.Equal(t, Person{}, back, "no field should be set")
	})

	t.Run("both", func(t *testing.T) {
		_, err := Person{NaturalPerson: &natural, LegalPerson: &legal}.Proto()
		require.ErrorIs(t, err, ErrInvalidPerson, "neither person should be dropped")
	})

	t.Run("kind without a message", func(t *testing.T) {
		var got Person
		require.NoError(t, got.FromProto(&pb.Person{Person: &pb.Person_LegalPerson{}}), "the message should convert")
		require.Equal(t, Person{LegalPerson: &LegalPerson{}}, got, "the kind should be kept")
	})

	t.Run("errors", func(t *testing.T) {
		original := Person{NaturalPerson: &natural}
		got := original
		err := got.FromProto(&pb.Person{Person: &pb.Person_LegalPerson{LegalPerson: &pb.LegalPerson{
			GeographicAddresses: []*pb.Address{{}},
		}}})
		require.ErrorContains(t, err, "legalPerson: geographicAddress[0]: addressType:", "the error should locate the field")
		require.Equal(t, original, got, "the person should be unchanged on an error")

		_, err = Person{LegalPerson: &LegalPerson{GeographicAddresses: []Address{{}}}}.Proto()
		require.ErrorContains(t, err, "legalPerson: geographicAddress[0]: addressType:", "the error should locate the field")
	})
}

func TestPersonValidate(t *testing.T) {
	natural, legal := fullNaturalPerson(), fullLegalPerson()
	valid := func() Person {
		copied := natural
		return Person{NaturalPerson: &copied}
	}

	cases := []validationCase[Person]{
		{name: "natural person"},
		{
			name:   "legal person",
			change: func(p *Person) { *p = Person{LegalPerson: &legal} },
		},
		{
			name:   "account numbers",
			change: func(p *Person) { p.AccountNumbers = []string{"10023909", "10023910"} },
		},
		{
			name:     "neither kind",
			change:   func(p *Person) { p.NaturalPerson = nil },
			failures: []failure{{"", RuleOneOf}},
		},
		{
			name:     "both kinds",
			change:   func(p *Person) { p.LegalPerson = &legal },
			failures: []failure{{"", RuleOneOf}},
		},
		{
			name: "both kinds are still checked",
			change: func(p *Person) {
				p.NaturalPerson, p.LegalPerson = &NaturalPerson{}, &LegalPerson{}
			},
			failures: []failure{
				{"", RuleOneOf},
				{"naturalPerson.name.nameIdentifier", RuleMinItems},
				{"legalPerson.name.nameIdentifier", RuleMinItems},
			},
		},
		{
			name:     "invalid natural person",
			change:   func(p *Person) { p.NaturalPerson.CountryOfResidence = "France" },
			failures: []failure{{"naturalPerson.countryOfResidence", RulePattern}},
		},
		{
			name:     "invalid legal person",
			change:   func(p *Person) { *p = Person{LegalPerson: &LegalPerson{}} },
			failures: []failure{{"legalPerson.name.nameIdentifier", RuleMinItems}},
		},
		{
			name:     "empty account number",
			change:   func(p *Person) { p.AccountNumbers = []string{""} },
			failures: []failure{{"accountNumber[0]", RuleRequired}},
		},
		{
			name:     "long account number",
			change:   func(p *Person) { p.AccountNumbers = []string{strings.Repeat("1", 513)} },
			failures: []failure{{"accountNumber[0]", RuleMaxLength}},
		},
		{
			name:     "repeated account number",
			change:   func(p *Person) { p.AccountNumbers = []string{"10023909", "10023909"} },
			failures: []failure{{"accountNumber[1]", RuleUniqueItems}},
		},
	}

	testValidate(t, "person", valid, cases)
}

func TestPersonIsZero(t *testing.T) {
	testCases := []struct {
		name     string
		person   Person
		expected bool
	}{
		{name: "zero value", person: Person{}, expected: true},
		{name: "empty account numbers", person: Person{AccountNumbers: []string{}}, expected: true},
		{name: "natural person", person: Person{NaturalPerson: &NaturalPerson{}}},
		{name: "legal person", person: Person{LegalPerson: &LegalPerson{}}},
		{name: "account numbers", person: Person{AccountNumbers: []string{"10023909"}}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.person.IsZero(), "only a person with nothing set should be zero")
		})
	}
}
