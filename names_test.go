package ivms

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNaturalPersonNames(t *testing.T) {
	testCases := []struct {
		name     string
		person   NaturalPerson
		expected []string
	}{
		{name: "no names"},
		{
			name: "every list in order",
			person: NaturalPerson{Name: NaturalPersonName{
				NameIdentifiers: []NaturalPersonNameID{
					{PrimaryIdentifier: "Wu", SecondaryIdentifier: "Xinli"},
					{PrimaryIdentifier: "Smith", SecondaryIdentifier: "Jane"},
				},
				LocalNameIdentifiers:    []LocalNaturalPersonNameID{{PrimaryIdentifier: "吴", SecondaryIdentifier: "信利"}},
				PhoneticNameIdentifiers: []LocalNaturalPersonNameID{{PrimaryIdentifier: "Woo", SecondaryIdentifier: "Shin Lee"}},
			}},
			expected: []string{"Xinli Wu", "Jane Smith", "信利 吴", "Shin Lee Woo"},
		},
		{
			name: "one part",
			person: NaturalPerson{Name: NaturalPersonName{
				NameIdentifiers: []NaturalPersonNameID{
					{PrimaryIdentifier: "Wu"},
					{SecondaryIdentifier: "Xinli"},
				},
			}},
			expected: []string{"Wu", "Xinli"},
		},
		{
			name: "space around the parts",
			person: NaturalPerson{Name: NaturalPersonName{
				NameIdentifiers: []NaturalPersonNameID{
					{PrimaryIdentifier: "  Wu ", SecondaryIdentifier: " Xinli  "},
					{PrimaryIdentifier: "\tvan der Berg\n", SecondaryIdentifier: "Mary Jane\u3000"},
					{PrimaryIdentifier: " Wu ", SecondaryIdentifier: "  "},
				},
			}},
			expected: []string{"Xinli Wu", "Mary Jane van der Berg", "Wu"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.person.Names(), "unexpected full names")
		})
	}
}

func TestLegalPersonNames(t *testing.T) {
	testCases := []struct {
		name     string
		person   LegalPerson
		expected []string
	}{
		{name: "no names"},
		{
			name: "every list in order",
			person: LegalPerson{Name: LegalPersonName{
				NameIdentifiers: []LegalPersonNameID{
					{LegalPersonName: "Acme Limited"},
					{LegalPersonName: "Acme"},
				},
				LocalNameIdentifiers:    []LocalLegalPersonNameID{{LegalPersonName: "アクメ"}},
				PhoneticNameIdentifiers: []LocalLegalPersonNameID{{LegalPersonName: "Ak Me"}},
			}},
			expected: []string{"Acme Limited", "Acme", "アクメ", "Ak Me"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.person.Names(), "unexpected names")
		})
	}
}

func TestWrapPerson(t *testing.T) {
	t.Run("Natural", func(t *testing.T) {
		natural := &NaturalPerson{}
		person := natural.Person()
		require.Same(t, natural, person.NaturalPerson, "the person should hold the natural person itself")
		require.Nil(t, person.LegalPerson, "a natural person is not a legal person")
		require.Empty(t, person.AccountNumbers, "wrapping adds no account numbers")
	})

	t.Run("Legal", func(t *testing.T) {
		legal := &LegalPerson{}
		person := legal.Person()
		require.Same(t, legal, person.LegalPerson, "the person should hold the legal person itself")
		require.Nil(t, person.NaturalPerson, "a legal person is not a natural person")
		require.Empty(t, person.AccountNumbers, "wrapping adds no account numbers")
	})
}
