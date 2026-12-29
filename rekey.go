package ivms

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"go.trisa.dev/ivms/pb"
)

// Loading of JSON written by the trisa/pkg/ivms101 package, which used other
// names for some keys and left out a code that had its zero value, and by
// protojson from its protocol buffers. The data is first rewritten to the form
// of the schema, and then decoded as usual.

// legacyValue is a type that [UnmarshalLegacyJSON] can load.
type legacyValue interface {
	IdentityPayload | Person | NaturalPerson | LegalPerson | Address
}

// UnmarshalLegacyJSON decodes JSON into v, accepting the form that the
// trisa/pkg/ivms101 package wrote, and the protojson form of its protocol
// buffers, as well as that of the IVMS 101.2023 schema, which is all that
// [json.Unmarshal] accepts. Use it to read data stored before moving to this
// package. It differs from [json.Unmarshal] in these ways:
//
//   - Keys may be in snake_case, plural, or another of the names that trisa
//     accepted. Codes may be in any case or be protocol buffer names, but not
//     numbers.
//   - Account numbers of an originator or beneficiary are moved to its first
//     person, returning [ErrNoPerson] if it has none.
//   - A list of transliteration methods may have only one, and a VASP with
//     nothing in it is left nil.
//   - A missing or unspecified payload version is read as [PayloadVersion101].
//   - An empty list is read as unset, and a sequence may be a string.
//   - A missing name or identifier type is read as MISC, a missing or MISC
//     address type as GEOG, and a missing or MISC legal person name type as
//     LEGL if no other name in its list is LEGL, and as TRAD otherwise.
//
// Keys that are not recognized are ignored. It returns [ErrConflictingValues]
// if two keys give different values for one field. v is replaced, and is left
// unchanged on an error or a JSON null.
func UnmarshalLegacyJSON[T legacyValue](data []byte, v *T) error {
	// Report a syntax error, including data after the value, before reading.
	if !json.Valid(data) {
		return json.Unmarshal(data, new(any))
	}

	// Numbers are kept as written, so that a large sequence is not rounded.
	var tree any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&tree); err != nil {
		return err
	}
	if tree == nil {
		return nil
	}

	var shape *legacyShape
	switch any(v).(type) {
	case *IdentityPayload:
		shape = legacyPayload
	case *Person:
		shape = legacyPerson
	case *NaturalPerson:
		shape = legacyNaturalPerson
	case *LegalPerson:
		shape = legacyLegalPerson
	case *Address:
		shape = legacyAddress
	}

	tree, err := shape.rewrite(tree)
	if err != nil {
		return err
	}
	rewritten, err := json.Marshal(tree)
	if err != nil {
		return err
	}

	decoded := new(T)
	if err := json.Unmarshal(rewritten, decoded); err != nil {
		return err
	}
	if payload, ok := any(decoded).(*IdentityPayload); ok {
		if err := movePartyAccountNumbers(rewritten, payload); err != nil {
			return err
		}
	}

	*v = *decoded
	return nil
}

// movePartyAccountNumbers reads the account numbers that data has on its
// originator and beneficiary, which the payload has no field for, and gives them
// to the persons of the payload.
func movePartyAccountNumbers(data []byte, payload *IdentityPayload) error {
	type party struct {
		AccountNumbers []string `json:"accountNumber"`
	}
	var parties struct {
		Originator  party `json:"originator"`
		Beneficiary party `json:"beneficiary"`
	}
	if err := json.Unmarshal(data, &parties); err != nil {
		return err
	}

	if err := moveAccountNumbers(payload.Originator.OriginatorPersons, parties.Originator.AccountNumbers); err != nil {
		return fmt.Errorf("originator: %w", err)
	}
	if err := moveAccountNumbers(payload.Beneficiary.BeneficiaryPersons, parties.Beneficiary.AccountNumbers); err != nil {
		return fmt.Errorf("beneficiary: %w", err)
	}
	return nil
}

//===========================================================================
// Rewriting
//===========================================================================

// legacyShape describes how to rewrite one kind of JSON object.
type legacyShape struct {
	// names maps every accepted key, in lower case, to the schema name.
	names map[string]string

	// objects are the fields that hold an object or a list of objects.
	objects map[string]*legacyShape

	// scalars rewrite the codes and dates. An empty one is removed, so that it
	// decodes as unset.
	scalars map[string]func(string) (string, error)

	// defaults are the values of fields whose key is missing.
	defaults map[string]any

	// finish makes any other change, after the fields have been rewritten.
	finish func(object map[string]any) error
}

// rewrite returns value, an object or a list of objects, in the form of the
// schema. Anything else is returned as it is, for decoding to reject.
func (s *legacyShape) rewrite(value any) (any, error) {
	switch value := value.(type) {
	case []any:
		for i, item := range value {
			rewritten, err := s.rewrite(item)
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", i, err)
			}
			value[i] = rewritten
		}
		return value, nil
	case map[string]any:
		return s.rewriteObject(value)
	default:
		return value, nil
	}
}

// rewriteObject rewrites one object.
func (s *legacyShape) rewriteObject(value map[string]any) (map[string]any, error) {
	object, err := s.rename(value)
	if err != nil {
		return nil, err
	}

	// protojson can write a list that is not set as an empty one.
	maps.DeleteFunc(object, func(_ string, field any) bool {
		list, ok := field.([]any)
		return ok && len(list) == 0
	})

	for name, fallback := range s.defaults {
		if _, ok := object[name]; !ok {
			object[name] = fallback
		}
	}

	for name, rewrite := range s.scalars {
		switch scalar := object[name].(type) {
		case nil:
			delete(object, name)
		case string:
			if scalar == "" {
				delete(object, name)
				continue
			}
			if object[name], err = rewrite(scalar); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		}
	}

	for name, shape := range s.objects {
		if field, ok := object[name]; ok {
			if object[name], err = shape.rewrite(field); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		}
	}

	if s.finish != nil {
		if err := s.finish(object); err != nil {
			return nil, err
		}
	}
	return object, nil
}

// rename gives each key of an object its schema name. Like [json.Unmarshal], it
// matches keys in any case. Where two keys give one field, an empty value gives
// way to the other, and different values are an error.
func (s *legacyShape) rename(value map[string]any) (map[string]any, error) {
	object := make(map[string]any, len(value))
	source := make(map[string]string, len(value))

	// Sorted so that an error always names the same pair of keys.
	for _, key := range slices.Sorted(maps.Keys(value)) {
		name, ok := s.names[strings.ToLower(key)]
		if !ok {
			name = key
		}

		if previous, ok := object[name]; ok {
			switch {
			case isEmptyJSON(value[key]) || reflect.DeepEqual(previous, value[key]):
				continue
			case !isEmptyJSON(previous):
				return nil, fmt.Errorf("%w: %q and %q differ", ErrConflictingValues, source[name], key)
			}
		}

		object[name] = value[key]
		source[name] = key
	}
	return object, nil
}

// isEmptyJSON reports whether a decoded JSON value holds nothing.
func isEmptyJSON(value any) bool {
	switch value := value.(type) {
	case nil:
		return true
	case string:
		return value == ""
	case []any:
		return len(value) == 0
	case map[string]any:
		return len(value) == 0
	default:
		return false
	}
}

// legacyNames inverts a table of the other names of each field.
func legacyNames(fields map[string][]string) map[string]string {
	names := make(map[string]string)
	for name, others := range fields {
		names[strings.ToLower(name)] = name
		for _, other := range others {
			names[strings.ToLower(other)] = name
		}
	}
	return names
}

// legacyCode adapts a Parse function to rewrite a code.
func legacyCode[C ~string](parse func(string) (C, error)) func(string) (string, error) {
	return func(text string) (string, error) {
		code, err := parse(text)
		return string(code), err
	}
}

// keepScalar leaves a value as it is, for one that only needs to be removed when
// empty.
func keepScalar(text string) (string, error) {
	return text, nil
}

// The MISC code that trisa had for address types and legal person name types,
// and IVMS 101.2023 does not.
const legacyMisc = "MISC"

// isLegacyMisc reports whether text names the MISC code of the protocol buffer
// enum with the prefix.
func isLegacyMisc(text, prefix string) bool {
	_, err := matchCode(text, prefix, []string{legacyMisc})
	return err == nil
}

//===========================================================================
// Shapes
//===========================================================================

// The other names of each field are the ones that trisa accepted when rekeying.
var (
	legacyAddress = &legacyShape{
		names: legacyNames(map[string][]string{
			"addressType":        {"address_type"},
			"department":         nil,
			"subDepartment":      {"sub_department"},
			"streetName":         {"street_name", "street"},
			"buildingNumber":     {"building_number", "number"},
			"buildingName":       {"building_name", "building"},
			"floor":              nil,
			"postBox":            {"post_box", "pob"},
			"room":               nil,
			"postcode":           {"post_code", "postalCode", "postal_code", "zipCode", "zip_code"},
			"townName":           {"town_name", "town", "city"},
			"townLocationName":   {"town_location_name", "locationName", "location_name"},
			"districtName":       {"district_name", "district"},
			"countrySubDivision": {"country_sub_division", "country_subdivision", "state", "province"},
			"addressLine":        {"addressLines", "address_line", "address_lines"},
			"country":            nil,
		}),
		scalars: map[string]func(string) (string, error){
			"addressType": func(text string) (string, error) {
				if isLegacyMisc(text, "ADDRESS_TYPE_CODE_") {
					return string(AddressTypeGeographic), nil
				}
				return legacyCode(ParseAddressTypeCode)(text)
			},
		},
		defaults: map[string]any{"addressType": string(AddressTypeGeographic)},
	}

	legacyNationalIdentification = &legacyShape{
		names: legacyNames(map[string][]string{
			"nationalIdentifier":     {"national_identifier", "number", "identifierNumber", "identifier_number"},
			"nationalIdentifierType": {"national_identifier_type"},
			"countryOfIssue":         {"country_of_issue", "country"},
			"registrationAuthority":  {"registration_authority", "ra"},
		}),
		scalars: map[string]func(string) (string, error){
			"nationalIdentifierType": legacyCode(ParseNationalIdentifierTypeCode),
		},
		defaults: map[string]any{"nationalIdentifierType": string(NationalIdentifierMisc)},
	}

	legacyDateAndPlaceOfBirth = &legacyShape{
		names: legacyNames(map[string][]string{
			"dateOfBirth":  {"date_of_birth", "dob"},
			"placeOfBirth": {"place_of_birth", "pob"},
		}),
		scalars: map[string]func(string) (string, error){"dateOfBirth": keepScalar},
	}

	legacyNaturalPersonNameID = &legacyShape{
		names: legacyNames(map[string][]string{
			"primaryIdentifier":   {"primary_identifier", "last_name", "lastName", "surname", "family_name", "familyName"},
			"secondaryIdentifier": {"secondary_identifier", "first_name", "firstName"},
			"nameIdentifierType":  {"name_identifier_type"},
		}),
		scalars: map[string]func(string) (string, error){
			"nameIdentifierType": legacyCode(ParseNaturalPersonNameTypeCode),
		},
		defaults: map[string]any{"nameIdentifierType": string(NaturalPersonNameMisc)},
	}

	// A MISC type is left for the list to resolve.
	legacyLegalPersonNameID = &legacyShape{
		names: legacyNames(map[string][]string{
			"legalPersonName":               {"legal_person_name", "name"},
			"legalPersonNameIdentifierType": {"legal_person_name_identifier_type"},
		}),
		scalars: map[string]func(string) (string, error){
			"legalPersonNameIdentifierType": func(text string) (string, error) {
				if isLegacyMisc(text, "LEGAL_PERSON_NAME_TYPE_CODE_") {
					return legacyMisc, nil
				}
				return legacyCode(ParseLegalPersonNameTypeCode)(text)
			},
		},
		defaults: map[string]any{"legalPersonNameIdentifierType": legacyMisc},
	}

	// The names of the lists of a person's name, which both kinds of person share.
	legacyNameLists = legacyNames(map[string][]string{
		"nameIdentifier":         {"nameIdentifiers", "name_identifier", "name_identifiers"},
		"localNameIdentifier":    {"localNameIdentifiers", "local_name_identifier", "local_name_identifiers"},
		"phoneticNameIdentifier": {"phoneticNameIdentifiers", "phonetic_name_identifier", "phonetic_name_identifiers"},
	})

	legacyNaturalPersonName = &legacyShape{
		names: legacyNameLists,
		objects: map[string]*legacyShape{
			"nameIdentifier":         legacyNaturalPersonNameID,
			"localNameIdentifier":    legacyNaturalPersonNameID,
			"phoneticNameIdentifier": legacyNaturalPersonNameID,
		},
	}

	legacyLegalPersonName = &legacyShape{
		names: legacyNameLists,
		objects: map[string]*legacyShape{
			"nameIdentifier":         legacyLegalPersonNameID,
			"localNameIdentifier":    legacyLegalPersonNameID,
			"phoneticNameIdentifier": legacyLegalPersonNameID,
		},
		finish: resolveLegalNameTypes,
	}

	legacyNaturalPerson = &legacyShape{
		names: legacyNames(map[string][]string{
			"name":                   {"names"},
			"geographicAddress":      {"geographicAddresses", "geographic_address", "geographic_addresses", "address", "addresses"},
			"nationalIdentification": {"national_identification"},
			"customerIdentification": {"customer_identification"},
			"dateAndPlaceOfBirth":    {"date_and_place_of_birth", "dob"},
			"countryOfResidence":     {"country_of_residence", "country"},
		}),
		objects: map[string]*legacyShape{
			"name":                   legacyNaturalPersonName,
			"geographicAddress":      legacyAddress,
			"nationalIdentification": legacyNationalIdentification,
			"dateAndPlaceOfBirth":    legacyDateAndPlaceOfBirth,
		},
	}

	legacyLegalPerson = &legacyShape{
		names: legacyNames(map[string][]string{
			"name":                   {"names"},
			"geographicAddress":      {"geographicAddresses", "geographic_address", "geographic_addresses", "address", "addresses"},
			"customerIdentification": {"customer_identification", "customerNumber", "customer_number"},
			"nationalIdentification": {"national_identification"},
			"countryOfRegistration":  {"country_of_registration", "country"},
		}),
		objects: map[string]*legacyShape{
			"name":                   legacyLegalPersonName,
			"geographicAddress":      legacyAddress,
			"nationalIdentification": legacyNationalIdentification,
		},
	}

	legacyPerson = &legacyShape{
		names: legacyNames(map[string][]string{
			"naturalPerson": {"natural_person"},
			"legalPerson":   {"legal_person"},
			"accountNumber": {"accountNumbers", "account_number", "account_numbers"},
		}),
		objects: map[string]*legacyShape{
			"naturalPerson": legacyNaturalPerson,
			"legalPerson":   legacyLegalPerson,
		},
	}

	legacyOriginator = &legacyShape{
		names: legacyNames(map[string][]string{
			"originatorPerson": {"originatorPersons", "originator_person", "originator_persons", "originator", "originators"},
			"accountNumber":    {"accountNumbers", "account_number", "account_numbers"},
		}),
		objects: map[string]*legacyShape{"originatorPerson": legacyPerson},
	}

	legacyBeneficiary = &legacyShape{
		names: legacyNames(map[string][]string{
			"beneficiaryPerson": {"beneficiaryPersons", "beneficiary_person", "beneficiary_persons", "beneficiary", "beneficiaries"},
			"accountNumber":     {"accountNumbers", "account_number", "account_numbers"},
		}),
		objects: map[string]*legacyShape{"beneficiaryPerson": legacyPerson},
	}

	legacyOriginatingVASP = &legacyShape{
		names:   legacyNames(map[string][]string{"originatingVASP": {"originating_vasp"}}),
		objects: map[string]*legacyShape{"originatingVASP": legacyPerson},
		finish:  removeEmpty("originatingVASP"),
	}

	legacyBeneficiaryVASP = &legacyShape{
		names:   legacyNames(map[string][]string{"beneficiaryVASP": {"beneficiary_vasp"}}),
		objects: map[string]*legacyShape{"beneficiaryVASP": legacyPerson},
		finish:  removeEmpty("beneficiaryVASP"),
	}

	legacyIntermediaryVASP = &legacyShape{
		names: legacyNames(map[string][]string{
			"intermediaryVASP": {"intermediaryVASPs", "intermediary_vasp", "intermediary_vasps"},
			"sequence":         nil,
		}),
		objects: map[string]*legacyShape{"intermediaryVASP": legacyPerson},
		finish:  finishIntermediaryVASP,
	}

	legacyTransferPath = &legacyShape{
		names:   legacyNames(map[string][]string{"transferPath": {"transfer_path"}}),
		objects: map[string]*legacyShape{"transferPath": legacyIntermediaryVASP},
	}

	legacyPayloadMetadata = &legacyShape{
		names: legacyNames(map[string][]string{
			"transliterationMethod": {"transliteration_method", "transliterationMethods", "transliteration_methods", "methods"},
			"payloadVersion":        {"payload_version"},
		}),
		scalars:  map[string]func(string) (string, error){"payloadVersion": legacyPayloadVersion},
		defaults: map[string]any{"payloadVersion": string(PayloadVersion101)},
		finish:   singleTransliterationMethod,
	}

	legacyPayload = &legacyShape{
		names: legacyNames(map[string][]string{
			"originator":      {"originators"},
			"beneficiary":     {"beneficiaries"},
			"originatingVASP": {"originating_vasp"},
			"beneficiaryVASP": {"beneficiary_vasp"},
			"transferPath":    {"transfer_path"},
			"payloadMetadata": {"payload_metadata"},
		}),
		objects: map[string]*legacyShape{
			"originator":      legacyOriginator,
			"beneficiary":     legacyBeneficiary,
			"originatingVASP": legacyOriginatingVASP,
			"beneficiaryVASP": legacyBeneficiaryVASP,
			"transferPath":    legacyTransferPath,
			"payloadMetadata": legacyPayloadMetadata,
		},
		finish: finishPayload,
	}
)

// removeEmpty removes a field that holds nothing, since an empty person cannot
// be decoded.
func removeEmpty(name string) func(map[string]any) error {
	return func(object map[string]any) error {
		if isEmptyJSON(object[name]) {
			delete(object, name)
		}
		return nil
	}
}

// finishIntermediaryVASP removes an empty VASP, and reads a sequence that is a
// string as a number, which is how protojson writes a uint64.
func finishIntermediaryVASP(vasp map[string]any) error {
	if text, ok := vasp["sequence"].(string); ok {
		// Any other string is left for decoding to reject.
		if _, err := strconv.ParseInt(text, 10, 64); err == nil {
			vasp["sequence"] = json.Number(text)
		}
	}
	return removeEmpty("intermediaryVASP")(vasp)
}

// legacyPayloadVersion gives the code of a protocol buffer payload version name,
// and leaves any other text for decoding to check. The names are not the codes
// with a prefix, so there is no Parse function for them.
func legacyPayloadVersion(text string) (string, error) {
	if strings.EqualFold(text, pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_UNSPECIFIED.String()) {
		return string(PayloadVersion101), nil
	}
	for code, enum := range payloadVersionEnums {
		if strings.EqualFold(text, enum.String()) {
			return string(code), nil
		}
	}
	return text, nil
}

// resolveLegalNameTypes gives a type to the names of a legal person whose type
// is MISC, one list at a time: LEGL for the first if the list has no LEGL name,
// and TRAD for the rest.
func resolveLegalNameTypes(name map[string]any) error {
	const key = "legalPersonNameIdentifierType"

	for _, list := range name {
		items, _ := list.([]any)
		legal := slices.ContainsFunc(items, func(item any) bool {
			id, _ := item.(map[string]any)
			return id[key] == string(LegalPersonNameLegal)
		})

		for _, item := range items {
			id, ok := item.(map[string]any)
			if !ok || id[key] != legacyMisc {
				continue
			}
			if legal {
				id[key] = string(LegalPersonNameTrading)
			} else {
				id[key] = string(LegalPersonNameLegal)
				legal = true
			}
		}
	}
	return nil
}

// singleTransliterationMethod replaces a list of transliteration methods with
// its one method, and parses the method.
func singleTransliterationMethod(metadata map[string]any) error {
	const key = "transliterationMethod"

	method := metadata[key]
	if list, ok := method.([]any); ok {
		switch len(list) {
		case 0:
			method = nil
		case 1:
			method = list[0]
		default:
			return fmt.Errorf("%s: %w: %d methods given", key, ErrConflictingValues, len(list))
		}
	}

	if isEmptyJSON(method) {
		delete(metadata, key)
		return nil
	}

	if text, ok := method.(string); ok {
		code, err := ParseTransliterationMethodCode(text)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		method = string(code)
	}
	metadata[key] = method
	return nil
}

// finishPayload removes VASPs with nothing in them, and gives a payload without
// metadata the default version.
func finishPayload(payload map[string]any) error {
	for _, name := range []string{"originatingVASP", "beneficiaryVASP"} {
		if err := removeEmpty(name)(payload); err != nil {
			return err
		}
	}

	if payload["payloadMetadata"] == nil {
		payload["payloadMetadata"] = map[string]any{"payloadVersion": string(PayloadVersion101)}
	}
	return nil
}
