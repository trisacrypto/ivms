package ivms

import (
	"fmt"
	"time"

	"go.trisa.dev/ivms/pb"
)

// NationalIdentification is a distinct identifier used by governments to
// uniquely identify a natural or legal person.
type NationalIdentification struct {
	// The type of the identifier.
	NationalIdentifierType NationalIdentifierTypeCode `json:"nationalIdentifierType" msgpack:"nationalIdentifierType"`

	// The identifier issued by an appropriate issuing authority.
	NationalIdentifier string `json:"nationalIdentifier" msgpack:"nationalIdentifier"`

	// The country of the issuing authority, as an ISO 3166-1 alpha-2 code or XX.
	CountryOfIssue string `json:"countryOfIssue,omitempty" msgpack:"countryOfIssue,omitempty"`

	// The code of the registration authority from the GLEIF Registration Authorities.
	RegistrationAuthority string `json:"registrationAuthority,omitempty" msgpack:"registrationAuthority,omitempty"`
}

// DateAndPlaceOfBirth records when and where a natural person was born.
type DateAndPlaceOfBirth struct {
	// The date on which the person was born.
	DateOfBirth Date `json:"dateOfBirth" msgpack:"dateOfBirth"`

	// The town, city, suburb, country subdivision, or country where the person was born.
	PlaceOfBirth string `json:"placeOfBirth" msgpack:"placeOfBirth"`
}

//===========================================================================
// Validation
//===========================================================================

// Validate checks the identification against the schema, returning
// [ValidationErrors] if it is not valid. It does not apply the extra
// requirements on the identification of legal persons.
func (n NationalIdentification) Validate() error {
	var v validation
	v.required("nationalIdentifierType", n.NationalIdentifierType != "")
	v.code("nationalIdentifierType", n.NationalIdentifierType, nationalIdentifierTypeCodes)

	v.required("nationalIdentifier", n.NationalIdentifier != "")
	v.text("nationalIdentifier", n.NationalIdentifier, 35)
	v.countryCode("countryOfIssue", n.CountryOfIssue, ValidCountryCodeOrXX)

	switch authority := n.RegistrationAuthority; {
	case authority == "":
	case !isRegistrationAuthorityFormat(authority):
		v.fail("registrationAuthority", RulePattern, `must be "RA" followed by six digits`)
	case !ValidRegistrationAuthority(authority):
		v.fail("registrationAuthority", RuleC10, "%q is not on the GLEIF Registration Authorities List", authority)
	}

	return v.err()
}

// now is the clock that dates are compared against. Tests replace it.
var now = time.Now

// Validate checks the date and place of birth against the schema, returning
// [ValidationErrors] if it is not valid. The date of birth must be before the
// current date in UTC.
func (d DateAndPlaceOfBirth) Validate() error {
	var v validation
	v.required("dateOfBirth", !d.DateOfBirth.IsZero())
	if _, err := d.DateOfBirth.MarshalText(); err != nil {
		v.fail("dateOfBirth", RuleDate, "cannot be written as YYYY-MM-DD")
	} else if !d.DateOfBirth.IsZero() {
		// Both are taken as days at midnight UTC, so that the time of day and
		// time zone of the date of birth do not matter.
		born, today := NewDate(d.DateOfBirth.Date()), NewDate(now().UTC().Date())
		if !born.Before(today.Time) {
			v.fail("dateOfBirth", RuleC2, "must be before the current date")
		}
	}

	v.required("placeOfBirth", d.PlaceOfBirth != "")
	v.text("placeOfBirth", d.PlaceOfBirth, 70)

	return v.err()
}

//===========================================================================
// Protocol Buffers
//===========================================================================

// Proto converts the identification to its protocol buffer message.
func (n NationalIdentification) Proto() (*pb.NationalIdentification, error) {
	identifierType, err := codeToProto(n.NationalIdentifierType, nationalIdentifierTypeEnums)
	if err != nil {
		return nil, fmt.Errorf("nationalIdentifierType: %w", err)
	}

	return &pb.NationalIdentification{
		NationalIdentifierType: identifierType,
		NationalIdentifier:     n.NationalIdentifier,
		CountryOfIssue:         n.CountryOfIssue,
		RegistrationAuthority:  n.RegistrationAuthority,
	}, nil
}

// FromProto replaces the identification with the contents of a protocol buffer
// message.
func (n *NationalIdentification) FromProto(msg *pb.NationalIdentification) error {
	if msg == nil {
		*n = NationalIdentification{}
		return nil
	}

	identifierType, err := codeFromProto(msg.GetNationalIdentifierType(), nationalIdentifierTypeEnums)
	if err != nil {
		return fmt.Errorf("nationalIdentifierType: %w", err)
	}

	*n = NationalIdentification{
		NationalIdentifierType: identifierType,
		NationalIdentifier:     msg.GetNationalIdentifier(),
		CountryOfIssue:         msg.GetCountryOfIssue(),
		RegistrationAuthority:  msg.GetRegistrationAuthority(),
	}
	return nil
}

// Proto converts the date and place of birth to its protocol buffer message.
func (d DateAndPlaceOfBirth) Proto() (*pb.DateAndPlaceOfBirth, error) {
	date, err := dateToProto(d.DateOfBirth)
	if err != nil {
		return nil, fmt.Errorf("dateOfBirth: %w", err)
	}

	return &pb.DateAndPlaceOfBirth{
		DateOfBirth:  date,
		PlaceOfBirth: d.PlaceOfBirth,
	}, nil
}

// FromProto replaces the date and place of birth with the contents of a protocol
// buffer message.
func (d *DateAndPlaceOfBirth) FromProto(msg *pb.DateAndPlaceOfBirth) error {
	if msg == nil {
		*d = DateAndPlaceOfBirth{}
		return nil
	}

	date, err := dateFromProto(msg.GetDateOfBirth())
	if err != nil {
		return fmt.Errorf("dateOfBirth: %w", err)
	}

	*d = DateAndPlaceOfBirth{
		DateOfBirth:  date,
		PlaceOfBirth: msg.GetPlaceOfBirth(),
	}
	return nil
}
