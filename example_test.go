package ivms

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
)

// Example decodes an IVMS 101 message and reads the originator's name.
func Example() {
	message := []byte(`{
		"originator": {"originatorPerson": [{"naturalPerson": {
			"name": {"nameIdentifier": [{"primaryIdentifier": "Smith", "nameIdentifierType": "LEGL"}]},
			"customerIdentification": "1002390"
		}}]},
		"beneficiary": {"beneficiaryPerson": [{"naturalPerson": {
			"name": {"nameIdentifier": [{"primaryIdentifier": "Barnes", "nameIdentifierType": "LEGL"}]}
		}}]},
		"payloadMetadata": {"payloadVersion": "101.2023"}
	}`)

	var payload IdentityPayload
	if err := json.Unmarshal(message, &payload); err != nil {
		log.Fatal(err)
	}

	person := payload.Originator.OriginatorPersons[0].NaturalPerson
	fmt.Println(person.Name.NameIdentifiers[0].PrimaryIdentifier)
	// Output: Smith
}

// Example_msgPack sends a person through MsgPack.
func Example_msgPack() {
	person := Person{NaturalPerson: &NaturalPerson{
		Name: NaturalPersonName{
			NameIdentifiers: []NaturalPersonNameID{{
				PrimaryIdentifier:  "Smith",
				NameIdentifierType: NaturalPersonNameLegal,
			}},
		},
	}}

	message, err := person.MarshalMsg(nil)
	if err != nil {
		log.Fatal(err)
	}

	var decoded Person
	if _, err := decoded.UnmarshalMsg(message); err != nil {
		log.Fatal(err)
	}

	fmt.Println(decoded.NaturalPerson.Name.NameIdentifiers[0].PrimaryIdentifier)
	// Output: Smith
}

// Example_protobuf converts a person to its protocol buffer message and back.
func Example_protobuf() {
	person := Person{NaturalPerson: &NaturalPerson{
		Name: NaturalPersonName{
			NameIdentifiers: []NaturalPersonNameID{{
				PrimaryIdentifier:  "Smith",
				NameIdentifierType: NaturalPersonNameLegal,
			}},
		},
	}}

	msg, err := person.Proto()
	if err != nil {
		log.Fatal(err)
	}

	var decoded Person
	if err := decoded.FromProto(msg); err != nil {
		log.Fatal(err)
	}

	fmt.Println(decoded.NaturalPerson.Name.NameIdentifiers[0].PrimaryIdentifier)
	// Output: Smith
}

// Example_validate reports everything that is wrong with an originator.
func Example_validate() {
	originator := Originator{OriginatorPersons: []Person{{NaturalPerson: &NaturalPerson{
		Name: NaturalPersonName{
			NameIdentifiers: []NaturalPersonNameID{{NameIdentifierType: NaturalPersonNameLegal}},
		},
		CountryOfResidence: "France",
	}}}}

	if failures, ok := errors.AsType[ValidationErrors](originator.Validate()); ok {
		for _, failure := range failures {
			fmt.Println(failure)
		}
	}
	// Output:
	// originatorPerson[0].naturalPerson.name.nameIdentifier[0].primaryIdentifier: is required (required)
	// originatorPerson[0].naturalPerson.countryOfResidence: must be two uppercase letters (pattern)
	// originatorPerson[0].naturalPerson: an originator needs an address, a customer or national identification, or a date and place of birth (C1)
}
