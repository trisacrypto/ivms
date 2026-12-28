package ivms

import (
	"encoding/json"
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
