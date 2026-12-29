# IVMS 101.2023 Conformance

This document records how `go.trisa.dev/ivms` compares with the official IVMS 101.2023 standard ("interVASP data model standard, Issue 1 FINAL"). It lists every place where the standard, the JSON schema, and the code disagree, so that each difference can be turned into a story or accepted on purpose.

The audit was done on 2026-12-29 against commit `37c7194`. It changed no code. To repeat it, see [Repeating the audit](#repeating-the-audit).

## Contents

- [How to read this document](#how-to-read-this-document)
- [Summary](#summary)
- [Findings](#findings)
- [Traceability](#traceability)
- [What was not checked](#what-was-not-checked)
- [Repeating the audit](#repeating-the-audit)

## How to read this document

The audit compares three sources:

- **Standard:** the PDF published at [intervasp.org](https://intervasp.org). Section numbers such as 5.2.6 refer to it.
- **Schema:** `testdata/ivms101.bundle.json`, bundled from `trisacrypto/ivms101`. A schema rule is either a keyword that a validator enforces, or a `$comment` that only describes a constraint.
- **Code:** the Go types, their decoders, their `Validate` methods, and the protocol buffer conversion.

The project rule is that the schema overrides the protocol buffers. Nothing ranks the standard against the schema, so a difference between those two is logged here and left for a decision.

Each finding has one of these classes:

| Class | Meaning |
|---|---|
| Schema differs | The schema and the standard disagree. The code follows one of them, and the finding says which. |
| Code differs | The code disagrees with both the standard and the schema. |
| Standard unclear | The standard contradicts itself, or can be read in more than one way. |
| Encoding limit | The difference only appears in the protocol buffer form. |

Unless a finding says otherwise, it was confirmed by running a payload through both the schema and `IdentityPayload.Validate`. The probe payloads were temporary and are not in the repository.

## Summary

The code implements every component, element, datatype, code list, and constraint of the standard. No element or code is missing, and none is misnamed against the schema. Where the code differs from the standard, it almost always does so because it follows the schema.

| ID | Finding | Class | Code follows |
|---|---|---|---|
| [F1](#f1-an-address-cannot-use-the-country-xx) | An address cannot use the country `XX` | Schema differs | Schema comment |
| [F2](#f2-an-address-cannot-have-both-forms) | An address cannot have both address lines and a street with a building | Schema differs | Schema |
| [F3](#f3-only-one-transliteration-method) | Only one transliteration method is allowed | Schema differs | Schema |
| [F4](#f4-lists-must-have-unique-items) | Lists must have unique items | Schema differs | Schema |
| [F5](#f5-c4-accepts-any-address-type-in-the-schema) | The schema accepts any address type for C4 | Schema differs | Standard |
| [F6](#f6-values-are-case-sensitive) | Values are case sensitive | Schema differs | Schema |
| [F7](#f7-a-vasp-entity-must-hold-its-person) | A VASP entity must hold its person | Schema differs | Schema |
| [F8](#f8-local-text-may-contain-line-breaks) | Local text may contain line breaks | Schema differs | Schema |
| [F9](#f9-the-schema-requires-three-entities) | The schema requires three entities | Schema differs | Schema |
| [F10](#f10-an-lei-must-pass-its-checksum) | An LEI must pass its checksum, and the standard's example LEI does not | Schema differs | Schema comment |
| [F11](#f11-empty-text-is-read-as-missing) | Empty text is read as missing | Code differs | Neither |
| [F12](#f12-dates-are-stricter-than-the-pattern) | Dates are stricter than the pattern, and `0001-01-01` is rejected | Code differs | Neither |
| [F13](#f13-a-sequence-written-as-00-is-rejected) | A sequence written as `0.0` is rejected | Code differs | Neither |
| [F14](#f14-invalid-utf-8-is-replaced-not-rejected) | Invalid UTF-8 is replaced, not rejected | Code differs | Neither |
| [F15](#f15-townname-has-two-multiplicities) | `townName` has two multiplicities | Standard unclear | Schema |
| [F16](#f16-two-element-names-are-spelled-two-ways) | Two element names are spelled two ways | Standard unclear | Schema |
| [F17](#f17-latin-text-is-printable-ascii) | "Latin characters and numbers" is printable ASCII | Standard unclear | Schema |
| [F18](#f18-c1-and-c4-apply-only-to-originators) | C1 and C4 apply only to originators | Standard unclear | Schema comment |
| [F19](#f19-c7-c9-and-c11-apply-only-to-legal-persons) | C7, C9, and C11 apply only to legal persons | Standard unclear | Standard, read literally |
| [F20](#f20-the-current-date-and-the-order-of-a-transfer-path) | The "current date" and the order of a transfer path are not defined | Standard unclear | Its own reading |
| [F21](#f21-the-business-examples-do-not-match-the-data-model) | The business examples do not match the data model | Standard unclear | Schema |
| [F22](#f22-an-unset-protocol-buffer-code-becomes-a-default) | An unset protocol buffer code becomes a default | Encoding limit | — |
| [F23](#f23-protocol-buffer-json-is-not-ivms-101-json) | Protocol buffer JSON is not IVMS 101 JSON | Encoding limit | — |

## Findings

### F1: An address cannot use the country `XX`

- **Standard:** C3 (5.2.6.2) says the value of `country` "must be present on the ISO-3166-1 alpha-2 codes or the value XX". The `CountryCode` datatype (5.3.13) includes `XX` for every element of that type.
- **Schema:** The `$comment` on `address.country` says the value "must be one of the ISO 3166-1 alpha-2 codes", with no `XX`. The comments on `countryOfIssue`, `countryOfResidence`, and `countryOfRegistration` do include `XX`. The only keyword is the pattern `^[A-Z]{2}$`, so a schema validator accepts `XX` everywhere.
- **Code:** `Address.Validate` checks `country` with `ValidCountryCode`, which rejects `XX` (`address.go`, `countries.go`). The other three fields use `ValidCountryCodeOrXX`.
- **Probe:** an address with `"country": "XX"` passes the schema and fails `Validate` with C3.

The code is stricter than the standard here because it follows the schema's comment.

### F2: An address cannot have both forms

- **Standard:** C8 says "There must be at least one occurrence of the element addressLine or (streetName and buildingName and/or buildingNumber)". That wording allows an address with both.
- **Schema:** `address` uses `oneOf` over the two forms, so an address with both is invalid.
- **Code:** `Address.Validate` fails C8 with "cannot have both address lines and a street name with a building".
- **Probe:** the address from Example 1 with an added `addressLine` fails both the schema and `Validate`.

The code is stricter than the standard and matches the schema.

### F3: Only one transliteration method

- **Standard:** `transliterationMethod` has multiplicity `[0..n]` (6.7.1).
- **Schema:** `transliterationMethod` is a single `TransliterationMethodCode`, not an array.
- **Code:** `PayloadMetadata.TransliterationMethod` is a single code. Decoding a JSON array fails.
- **Protocol buffers:** `transliteration_method` is `repeated`, as the standard has it. `PayloadMetadata.FromProto` returns an error for two or more methods.
- **Probe:** `"transliterationMethod": ["hani"]` fails the schema and fails to decode. `"transliterationMethod": "hani"` passes both.

A payload that names two scripts, which the standard allows, cannot be represented.

### F4: Lists must have unique items

- **Standard:** No list has a uniqueness rule.
- **Schema:** Every array has `uniqueItems: true`: `originatorPerson`, `beneficiaryPerson`, `transferPath`, `nameIdentifier`, `localNameIdentifier`, `phoneticNameIdentifier`, `geographicAddress`, `accountNumber`, and `addressLine`.
- **Code:** `validation.uniqueItems` reports a repeat with the rule `uniqueItems`.
- **Probe:** `"accountNumber": ["10023909", "10023909"]` fails both the schema and `Validate`.

The code is stricter than the standard and matches the schema. An address that repeats an address line is the case most likely to appear in real data.

### F5: C4 accepts any address type in the schema

- **Standard:** C4 requires a legal person originator to have a `geographicAddress` "with an addressType value of 'GEOG'", or a customer or national identification.
- **Schema:** The keywords only require that `geographicAddress` is present, with any address type. The type is named only in a `$comment`.
- **Code:** `validation.originatorInformation` requires the `GEOG` type (`identity.go`).
- **Probe:** a legal person originator whose only identification is a `HOME` address passes the schema and fails `Validate` with C4.

The code follows the standard, and the schema is looser. This is a candidate for an upstream schema issue.

### F6: Values are case sensitive

- **Standard:** Section 1.5 says "Unless otherwise specified, all values are case insensitive." The only exception it names is `accountNumber`.
- **Schema:** Codes are matched with `const`, and country codes, registration authorities, and LEIs with uppercase patterns. All are case sensitive.
- **Code:** The decoders and `Validate` match exactly. `ParseNaturalPersonNameTypeCode` and the other `Parse` functions ignore case, but decoding does not use them.
- **Probe:** `"nameIdentifierType": "legl"`, `"country": "us"`, `"transliterationMethod": "HANI"`, and `"registrationAuthority": "ra000553"` each fail both the schema and the code.

Section 1.5 may be meant to say that receivers compare values without regard to case, not that senders may write codes in any case. The code lists and patterns in section 5.3 are written in one case only.

### F7: A VASP entity must hold its person

- **Standard:** The `originatingVASP` element of the OriginatingVASP entity has multiplicity `[0..1]` (6.4.1), and so does `beneficiaryVASP` (6.5.1). An entity with no person in it is therefore allowed.
- **Schema:** The inner `originatingVASP` and `beneficiaryVASP` are `required`.
- **Code:** `OriginatingVASP.Validate` reports the missing person as a `oneOf` failure.
- **Probe:** `"originatingVASP": {}` fails both the schema and `Validate`.

The code matches the schema. Leaving the whole entity out is valid everywhere, so little is lost.

### F8: Local text may contain line breaks

- **Standard:** `LocalMax100Text` (5.3.2) has the pattern `^.{1,100}$`. In most regular expression dialects, `.` does not match a line break.
- **Schema:** `LocalMax100Text` uses `minLength: 1` and `maxLength: 100` with no pattern.
- **Code:** `validation.localText` counts Unicode code points and has no pattern.
- **Probe:** a local name of `"a\nb"` passes both the schema and `Validate`. A name of 100 characters outside the Basic Multilingual Plane passes both, and 101 characters fails both.

The code matches the schema. Both count code points, which is the natural reading of "100 characters".

### F9: The schema requires three entities

- **Standard:** Section 6 describes six entities and does not say which of them a payload must contain.
- **Schema:** `originator`, `beneficiary`, and `payloadMetadata` are `required`.
- **Code:** `IdentityPayload.Validate` reports each missing one through its own required element, such as `payloadMetadata.payloadVersion`.
- **Probe:** a payload with no `payloadMetadata` fails both.

The code matches the schema. The standard's elements `originatorPerson [1..n]`, `beneficiaryPerson [1..n]`, and `payloadVersion [1..1]` support the schema's reading.

### F10: An LEI must pass its checksum

- **Standard:** C11 requires an LEI to follow the `LEIText` datatype (5.3.8), which is the pattern `^[0-9A-Z]{18}[0-9]{2}$` and nothing more.
- **Schema:** `LEIText` has the same pattern and a `$comment` that asks for a correct ISO 17442 check digit and an active status in the Global LEI Index. The `nationalIdentifier` element itself is `Max35Text`, so no keyword applies the pattern.
- **Code:** `validation.legalIdentification` checks the ISO 17442 checksum with `go.trisa.dev/lei`. It does not check the Global LEI Index, which would need network access.
- **Probe:** `3M5E1GQKGL17HI8CPN20`, the LEI in the standard's Example 1, matches the pattern and fails the checksum. Example 1 as printed therefore fails `Validate` with C11.

The code is stricter than the standard. `testdata/README.md` already records that the upstream example LEI was replaced for this reason.

### F11: Empty text is read as missing

- **Standard and schema:** Every text datatype has a minimum length of 1.
- **Code:** An empty string is the zero value of a field, so the code cannot tell `"secondaryIdentifier": ""` from a missing element. It accepts the payload, and leaves the element out when it encodes again.
- **Probe:** `"secondaryIdentifier": ""` fails the schema and passes `Validate`.

`README.md` documents this, and `parity_test.go` allows for it. A required element that is empty is still reported as `required`.

### F12: Dates are stricter than the pattern

- **Standard and schema:** `Date` (5.3.11) is the pattern `^([0-9]{4})-([0-9]{2})-([0-9]{2})$`, described as compliant with ISO 8601.
- **Code:** `Date.UnmarshalText` also requires a real calendar day, and rejects `0001-01-01` because it cannot be told apart from the zero value.
- **Probe:** `2023-02-30` and `0001-01-01` pass the schema and fail to decode. `0000-01-01` passes both.

Rejecting `2023-02-30` agrees with "compliant with ISO 8601". Rejecting `0001-01-01` is a limit of the implementation with no practical effect on dates of birth.

### F13: A sequence written as `0.0` is rejected

- **Standard:** `Number` (5.3.16) is an integer of at most 18 digits.
- **Schema:** `type: integer`, which in JSON Schema 2020-12 accepts `0.0`.
- **Code:** `Sequence` is an `int64`, and `encoding/json` does not decode `0.0` into one.
- **Probe:** `"sequence": 0.0` passes the schema and fails to decode.

The code agrees with the standard's "fractionDigits: 0". This matters only if a sender writes integers with a fraction.

### F14: Invalid UTF-8 is replaced, not rejected

- **Standard:** Section 7.1 says "Data shall be submitted using UTF-8 character encoding."
- **Code:** `encoding/json` replaces each invalid byte in a string with U+FFFD and reports no error.
- **Probe:** a local name with the byte `0xFF` in it decodes and passes `Validate`.

This was checked for JSON only. In a `Max*Text` element the replacement character then fails the pattern, so only the local and phonetic name elements are affected.

### F15: `townName` has two multiplicities

The Address structure table (5.2.6.1) gives `townName` as `[1..1]`. The element definition (5.2.6.3.11) gives it as `[0..1]`. The schema and the code treat it as optional, so an address with no `townName` passes both.

### F16: Two element names are spelled two ways

- **`postcode` and `postCode`:** The Address table and Example 1 use `postcode`. The element heading (5.2.6.3.10) uses `postCode`. The schema and the Go JSON and MsgPack tags use `postcode`. JSON decoding matches keys without regard to case, so it reads either spelling. MsgPack decoding does not.
- **`naturalPersonNameIdentifierType` and `nameIdentifierType`:** The NaturalPersonNameID table and element (5.2.4) use the long name. LocalNaturalPersonNameID (5.2.5) and both business examples use `nameIdentifierType`. The schema and the code use `nameIdentifierType`.

A payload that uses `naturalPersonNameIdentifierType` fails the schema. In the code, `json.Unmarshal` ignores the unknown key, and `Validate` then reports the type as missing, with a C6 failure beside it.

### F17: Latin text is printable ASCII

Each `Max*Text` datatype is defined as "limited to Latin characters and numbers", and section 7.1 describes Latin script as "A to Z, a to z" with Arabic numerals. The pattern for the same datatypes is `^[ -~]{1,N}$`, which is every printable ASCII character, including spaces and punctuation. The schema and the code follow the pattern. A Latin letter with a diacritic, such as `í`, fails both, although a transliteration made under ISO 9 or ISO 233 can produce one.

### F18: C1 and C4 apply only to originators

The standard lists C1 and C4 against the Beneficiary, OriginatingVASP, BeneficiaryVASP, IntermediaryVASP, and TransferPath entities. The text of each begins "If the originator is". The schema applies both to `originatorPerson` only, and says so in a `$comment`. The code does the same in `Originator.Validate`. A beneficiary with only a name, as in Example 1, passes both.

### F19: C7, C9, and C11 apply only to legal persons

C7, C9, and C11 each name a legal person, and the code applies them only to the `nationalIdentification` of a `LegalPerson`. A natural person may therefore have:

- an identifier of type `LEIX` that is not an LEI
- an identifier of type `RAID` with no registration authority
- a registration authority together with a country of issue

Each of these passes the schema and `Validate`. C10 has no such limit, and the code applies it to every `registrationAuthority`. Example 2 gives a natural person a `RAID` identifier with a registration authority, which suggests the authors expected the pairing, but no constraint requires it.

### F20: The "current date" and the order of a transfer path

- **C2:** A date of birth must be "prior to the current date". The standard does not name a time zone. The code compares days in UTC, so a date of birth equal to today's date in UTC fails.
- **C12:** Sequence values must start "from 0 and remain uninterrupted through to the final instance". The code requires the values to be exactly 0 to n−1, in any list order. A path listed as sequence 1 and then 0 passes. A reading that also requires list order would reject it.

The schema states both constraints only in comments.

### F21: The business examples do not match the data model

Section 8 was transcribed and run. Example 2 passes the schema and `Validate` once the problems below are corrected. Example 1 then passes the schema and fails `Validate` only on its LEI ([F10](#f10-an-lei-must-pass-its-checksum)).

- Both examples give `payloadVersion` as `IVMS101.2023`. The `PayloadVersionCode` list (5.3.18) has `101.2023`, and the printed value fails both the schema and decoding.
- Example 1 puts `name` directly under `originatingVASP`, with no `legalPerson` level.
- Example 2 lists `PayloadMetadata` twice, once for each of its elements.
- Example 2's `localNameIdentifier` is typed `LEGL`, which is valid.

The files in `testdata/examples/` come from the schema repository and already use the corrected forms.

### F22: An unset protocol buffer code becomes a default

A proto3 enum that is not set reads as its zero value, so the conversion cannot report a required code as missing:

| Message field left unset | Read by `FromProto` as |
|---|---|
| `NationalIdentification.national_identifier_type` | `MISC` |
| `NaturalPersonNameId.name_identifier_type` | `MISC` |
| `PayloadMetadata.payload_version` | `101` |
| `Address.address_type` | an error, because `ADDRESS_TYPE_CODE_MISC` has no IVMS code |

The first, third, and fourth rows were run. A national identification with no type converts to `MISC` and passes `Validate`. The enum values `LEGAL_PERSON_NAME_TYPE_CODE_MISC` and `ADDRESS_TYPE_CODE_MISC` are not in the standard. They cannot be removed, because TRISA nodes already exchange these messages.

### F23: Protocol buffer JSON is not IVMS 101 JSON

This finding comes from reading the `.proto` files and was not run. The JSON names that `protojson` writes differ from the standard's element names:

| Standard and schema | `protojson` |
|---|---|
| `originatorPerson` | `originatorPersons` |
| `beneficiaryPerson` | `beneficiaryPersons` |
| `postcode` | `postCode` |
| `originatingVASP`, `beneficiaryVASP`, `intermediaryVASP` | `originatingVasp`, `beneficiaryVasp`, `intermediaryVasp` |

`Originator` and `Beneficiary` also carry `account_numbers`, which the standard puts on `Person`. To write IVMS 101 JSON, convert to the Go types with `FromProto` and encode those.

## Traceability

These tables cover every requirement in sections 5 to 7. "Conforms" means the code agrees with the standard. A finding number means the row has a difference described above.

### Components (5.2) and entities (6)

Element names, multiplicities, and datatypes were compared with the struct fields, their `json` and `msgpack` tags, and each `Validate` method.

| Section | Component or entity | Go type | Result |
|---|---|---|---|
| 5.2.1 | Person | `Person` | Conforms. Exactly one kind of person is enforced on decoding and in `Validate`. Lists: F4 |
| 5.2.2 | NaturalPerson | `NaturalPerson` | Conforms |
| 5.2.3 | NaturalPersonName | `NaturalPersonName` | Conforms |
| 5.2.4 | NaturalPersonNameID | `NaturalPersonNameID` | F16 |
| 5.2.5 | LocalNaturalPersonNameID | `LocalNaturalPersonNameID` | Conforms. Text: F8 |
| 5.2.6 | Address | `Address` | F1, F2, F15, F16 |
| 5.2.7 | DateAndPlaceOfBirth | `DateAndPlaceOfBirth` | Conforms. Dates: F12 |
| 5.2.8 | NationalIdentification | `NationalIdentification` | Conforms |
| 5.2.9 | LegalPerson | `LegalPerson` | Conforms |
| 5.2.10 | LegalPersonName | `LegalPersonName` | Conforms |
| 5.2.11 | LegalPersonNameID | `LegalPersonNameID` | Conforms |
| 5.2.12 | LocalLegalPersonNameID | `LocalLegalPersonNameID` | Conforms. Text: F8 |
| 5.2.13 | IntermediaryVASP | `IntermediaryVASP` | Conforms. Number form: F13 |
| 6.2 | Originator | `Originator` | Conforms |
| 6.3 | Beneficiary | `Beneficiary` | Conforms. Constraint scope: F18 |
| 6.4 | OriginatingVASP | `OriginatingVASP` | F7 |
| 6.5 | BeneficiaryVASP | `BeneficiaryVASP` | F7 |
| 6.6 | TransferPath | `TransferPath` | Conforms. Order: F20 |
| 6.7 | PayloadMetadata | `PayloadMetadata` | F3 |

### Datatypes (5.3)

| Section | Datatype | Where checked | Result |
|---|---|---|---|
| 5.3.1, 5.3.3–5.3.7 | `Max100Text`, `Max50Text`, `Max70Text`, `Max35Text`, `Max16Text`, `Max512Text` | `validation.text` | Pattern and lengths conform. F11, F17 |
| 5.3.2 | `LocalMax100Text` | `validation.localText` | F8, F11 |
| 5.3.8 | `LEIText` | `validation.legalIdentification` | F10 |
| 5.3.9 | `NaturalPersonNameTypeCode` | `codes.go` | All 5 codes conform. Case: F6 |
| 5.3.10 | `LegalPersonNameTypeCode` | `codes.go` | All 3 codes conform. Case: F6 |
| 5.3.11 | `Date` | `date.go` | F12 |
| 5.3.12 | `AddressTypeCode` | `codes.go` | All 3 codes conform. Case: F6 |
| 5.3.13 | `CountryCode` | `validation.countryCode` | Pattern conforms. F1, F6 |
| 5.3.14 | `RegistrationAuthority` | `gleif.go` | Pattern conforms. Case: F6 |
| 5.3.15 | `NationalIdentifierTypeCode` | `codes.go` | All 10 codes conform. Case: F6 |
| 5.3.16 | `Number` | `IntermediaryVASP.Validate` | 18 digits conform. F13 |
| 5.3.17 | `TransliterationMethodCode` | `codes.go` | All 13 codes conform, and match the 12 scripts of section 7.3 plus `othr`. Case: F6 |
| 5.3.18 | `PayloadVersionCode` | `codes.go` | Both codes conform |

### Constraints

| Constraint | Where checked | Result |
|---|---|---|
| C1 OriginatorInformationNaturalPerson | `validation.originatorInformation` | Conforms for originators. Every address type satisfies it, because the three it names are the whole code list. Scope: F18 |
| C2 DateInPast | `DateAndPlaceOfBirth.Validate` | Conforms. Time zone: F20 |
| C3 Country | `validation.countryCode` | Conforms for the three fields that accept `XX`. Address: F1. Codes that ISO 3166-1 does not assign, such as `XK`, `UK`, `EU`, and `AN`, are rejected |
| C4 OriginatorInformationLegalPerson | `validation.originatorInformation` | Conforms. Schema: F5. Scope: F18 |
| C5 LegalNamePresentLegalPerson | `LegalPersonName.Validate` | Conforms |
| C6 LegalNamePresentNaturalPerson | `NaturalPersonName.Validate` | Conforms. Only `nameIdentifier` counts, not the local or phonetic names |
| C7 ValidNationalIdentifierLegalPerson | `validation.legalIdentification` | Conforms. Scope: F19 |
| C8 ValidAddress | `Address.Validate` | F2 |
| C9 CompleteNationalIdentifierLegalPerson | `validation.legalIdentification` | Conforms. Scope: F19 |
| C10 RegistrationAuthority | `NationalIdentification.Validate` | Conforms, against GLEIF list version 1.9 of 2026-09-30 in `data/gleif-ra.txt` |
| C11 ValidLEI | `validation.legalIdentification` | F10. Scope: F19 |
| C12 sequentialIntegrity | `validation.sequence` | Conforms. Order: F20 |

### Character sets (7)

| Section | Requirement | Result |
|---|---|---|
| 7.1 | UTF-8 encoding | F14 |
| 7.1 | Latin script unless otherwise specified | Enforced by the `Max*Text` pattern. F17 |
| 7.2 | National language only in elements prefixed "local" | Conforms. Only `localNameIdentifier` and `phoneticNameIdentifier` accept other scripts |
| 7.3 | Transliteration standards | The code records which method was used and does not transliterate. That matches the standard, which does not ask an implementation of the data model to transliterate |

## What was not checked

- **MsgPack.** The `msgpack` tags were compared with the `json` tags by reading. No MsgPack payloads were probed.
- **Protocol buffer round trips.** The findings on protocol buffers come from the `.proto` files and from a few direct calls to `FromProto`. The existing tests in `pb/` and `roundtrip_test.go` were not re-examined.
- **Legacy loading.** `UnmarshalLegacyJSON` and `Scan` read data that the standard does not describe, and were left out.
- **The GLEIF list.** The embedded list was not compared with the current list at gleif.org.
- **Sections 1 to 4.** These hold definitions, background, scope, and principles. Only the rules in sections 1.3 to 1.5 can be tested, and they are covered by F6 and F16.

## Repeating the audit

The PDF is not committed. Download "IVMS101.2023 interVASP data model standard" from the download section of [intervasp.org](https://intervasp.org/) and save it as `ivms101.2023.pdf` in the repository root, where `.gitignore` excludes it. On 2026-12-29 the file was at:

```
https://cdn.prod.website-files.com/648841abc97f28489cc3f2ce/6656e9c60c3029989dcd7431_IVMS101.2023%20interVASP%20data%20model%20standard.pdf
```

The prompt below asks an agent to do the same audit again. It works with any agent that can read the repository, run Go tests, and fetch a URL.

```text
Audit this repository against the official IVMS 101.2023 standard and update
CONFORMANCE.md with the results.

Setup
1. Read AGENTS.md and CONFORMANCE.md in full before doing anything else.
2. If ivms101.2023.pdf is not in the repository root, download it. Open
   https://intervasp.org/, find the "download IVMS 101.2023" link, and save the
   PDF as ivms101.2023.pdf. Do not commit it; .gitignore excludes it. If the
   download fails, stop and say so. Do not audit from memory of the standard.
3. Confirm the title page says "IVMS 101.2023" and note the issue ("Issue 1
   FINAL" at the last audit). If the issue has changed, say so at the top of
   your report and list what changed in the standard.
4. Extract the text of the PDF, for example with `pdftotext -layout`. Look at
   the page images for tables that the text extraction garbles.

Sources
Compare three sources and keep them apart in everything you write:
- the standard, which is the PDF;
- the schema, testdata/ivms101.bundle.json, noting whether each rule is a
  keyword or only a $comment;
- the code: the Go types and tags, the decoders, each Validate method, and the
  protocol buffers in proto/ivms101 with their Proto and FromProto methods.

Method
Work through the standard in this order, one pass each:
1. Datatypes (section 5.3): every pattern, length, and code list.
2. Components (section 5.2): every element name, multiplicity, and datatype.
3. Constraints C1 to C12: the logic of each, and every entity it is listed on.
4. Entities (section 6).
5. Character sets (section 7).
6. Business examples (section 8): transcribe each one exactly as printed, then
   decode and validate it.
7. Protocol buffers and MsgPack: the same element and multiplicity checks.
8. Sections 1.3 to 1.5: naming and case sensitivity.

For every requirement, record whether the code conforms. For every difference
between any two of the three sources, write a finding.

Confirm each finding before you log it. Write a temporary test in the root
package that runs a minimal payload through both the schema (see payloadSchema
in parity_test.go) and IdentityPayload.Validate, and record what each one
accepts or rejects. Delete the temporary test before you finish, and check
with `git status` that it is gone. If you could not run a probe for a finding,
say that the finding comes from reading only.

Rules
- Do not change any code, schema, fixture, or generated file. This is an audit.
  Log every difference between the standard and the schema as a finding, and
  leave the decision about which one wins to the maintainers.
- Check every existing finding in CONFORMANCE.md again. Keep its ID if it still
  holds. If it no longer holds, move it to a "Resolved" section with the commit
  that resolved it; do not delete it or reuse its ID. Give new findings the
  next free ID.
- Keep the document's structure: summary table, findings, traceability tables,
  what was not checked, and this section. Update the audit date and the commit
  at the top, the GLEIF list version in the C10 row, and the download URL above
  if it has changed.
- Cover the gaps listed under "What was not checked" if you can, and update
  that section to match what you did.
- Follow the documentation rules in AGENTS.md, and run `npx cspell
  CONFORMANCE.md` before you finish.
- Do not commit or push unless asked.

Report
When you finish, list the new findings, the findings that changed, and the
findings that were resolved, and say which probes you ran.
```
