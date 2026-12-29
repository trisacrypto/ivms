# Migrating from `trisa/pkg/ivms101`

This guide is for code that uses `github.com/trisacrypto/trisa/pkg/ivms101` and is moving to `go.trisa.dev/ivms`. Read [Before you switch](#before-you-switch) first, because two of the differences can lose data without an error. The rest lists what replaces each part of the old package.

## Contents

- [Before you switch](#before-you-switch)
- [Loading stored data](#loading-stored-data)
- [Types](#types)
- [Helpers](#helpers)
- [Code constants](#code-constants)
- [Errors](#errors)

## Before you switch

**Don't read old JSON with `json.Unmarshal`.** `trisa` wrote some keys that the new types don't have, such as `originatorPersons`. `json.Unmarshal` ignores them, so an old identity payload decodes with no error and no originator or beneficiary. Use `UnmarshalLegacyJSON` or `Scan`.

**Old code can't read all of the new JSON.** By default, `trisa` reads a payload written by this package with no error and no originator or beneficiary. If both versions share a database, move the readers first. Calling `ivms101.AllowRekeying()` in the old code lets it find the persons, but it still drops the `customerIdentification` of a legal person.

**Don't link both packages into one program.** Both register the same protocol buffer names, so the program panics at start-up. See [Registry conflict with TRISA](README.md#registry-conflict-with-trisa).

## Loading stored data

`Scan` and `UnmarshalLegacyJSON` read JSON written by `trisa`, protojson from its protocol buffers, and the new form:

```go
var payload ivms.IdentityPayload
if err := ivms.UnmarshalLegacyJSON(data, &payload); err != nil {
	return err
}
```

`UnmarshalLegacyJSON` accepts an `IdentityPayload`, `Person`, `NaturalPerson`, `LegalPerson`, or `Address`. It changes some values as it loads them:

| In the old data | Loaded as |
|---|---|
| Account numbers on the originator or beneficiary | Account numbers of its first person |
| A legal person's `customerNumber` | `customerIdentification` |
| A list with one transliteration method | That method |
| No payload version | `101` |
| A missing name or national identifier type | `MISC` |
| A missing or `MISC` address type | `GEOG` |
| A missing or `MISC` legal person name type | `LEGL` if no other name in its list is `LEGL`, and `TRAD` otherwise |
| A VASP with nothing in it | `nil` |

Some old data does not load, and returns an error instead:

- a code that is not on its list, or a code written as a number;
- a date of birth that is not a real day written as `YYYY-MM-DD`;
- a person that is not exactly one of a natural or legal person;
- account numbers on a party that has no person;
- two or more transliteration methods, or two keys that give different values for one field.

`trisa` did not check all of these when it stored data, so try loading your existing rows before you switch. Loading does not validate, so call `Validate` if you need to know that a row meets IVMS 101.2023.

## Types

The new types are plain Go structs with the field names of the IVMS 101.2023 JSON schema. The protocol buffer types are in the [`pb` package](README.md#protocol-buffers), and every payload type converts to and from them with `Proto` and `FromProto`.

This table gives the replacement in `ivms` for each type in `trisa`. The [helpers](#helpers) and [errors](#errors) tables cover `Validator`, `ValidationErrors`, `FieldError`, and `WrappedError`.

| `trisa` | `ivms` |
|---|---|
| `IdentityPayload` | `IdentityPayload` |
| `Originator` | `Originator` |
| `Beneficiary` | `Beneficiary` |
| `OriginatingVasp` | `OriginatingVASP` |
| `BeneficiaryVasp` | `BeneficiaryVASP` |
| `IntermediaryVasp` | `IntermediaryVASP` |
| `TransferPath` | `TransferPath` |
| `PayloadMetadata` | `PayloadMetadata` |
| `Person` | `Person` |
| `Person_NaturalPerson` | None: set `Person.NaturalPerson` |
| `Person_LegalPerson` | None: set `Person.LegalPerson` |
| `NaturalPerson` | `NaturalPerson` |
| `NaturalPersonName` | `NaturalPersonName` |
| `NaturalPersonNameId` | `NaturalPersonNameID` |
| `LocalNaturalPersonNameId` | `LocalNaturalPersonNameID` |
| `Address` | `Address` |
| `DateAndPlaceOfBirth` | `DateAndPlaceOfBirth` |
| `NationalIdentification` | `NationalIdentification` |
| `LegalPerson` | `LegalPerson` |
| `LegalPersonName` | `LegalPersonName` |
| `LegalPersonNameId` | `LegalPersonNameID` |
| `LocalLegalPersonNameId` | `LocalLegalPersonNameID` |
| `NaturalPersonNameTypeCode` | `NaturalPersonNameTypeCode`, a string rather than a number |
| `LegalPersonNameTypeCode` | `LegalPersonNameTypeCode`, a string rather than a number |
| `AddressTypeCode` | `AddressTypeCode`, a string rather than a number |
| `NationalIdentifierTypeCode` | `NationalIdentifierTypeCode`, a string rather than a number |
| `TransliterationMethodCode` | `TransliterationMethodCode`, a string rather than a number |

Every message type in the first column, from `IdentityPayload` to `LocalLegalPersonNameId`, is also in the `pb` package under its old name, as are the five code types. So are their getters, the long enum constants such as `AddressTypeCode_ADDRESS_TYPE_CODE_HOME`, the `_name` and `_value` maps, and the `File_ivms101_…` descriptors. Use them where you need the protocol buffers themselves.

The types also differ in these ways:

| `trisa` | `ivms` |
|---|---|
| Pointers to nested messages, and getters such as `GetName()` | Values, and pointers only for optional parts. There are no getters |
| `Person.Person`, holding a `Person_NaturalPerson` or `Person_LegalPerson` | `Person.NaturalPerson` or `Person.LegalPerson` |
| No account numbers on a person | `Person.AccountNumbers` |
| `Originator.AccountNumbers`, `Beneficiary.AccountNumbers` | On each person |
| `IdentityPayload.OriginatingVasp`, `BeneficiaryVasp` | `OriginatingVASP`, `BeneficiaryVASP` |
| `OriginatingVasp`, `BeneficiaryVasp`, `IntermediaryVasp` | `OriginatingVASP`, `BeneficiaryVASP`, `IntermediaryVASP` |
| `NaturalPersonNameId`, `LegalPersonNameId`, and the local forms | `NaturalPersonNameID`, `LegalPersonNameID`, and the local forms |
| `LegalPerson.CustomerNumber` | `LegalPerson.CustomerIdentification` |
| Enum codes, such as `ADDRESS_TYPE_CODE_HOME` | String codes, such as `HOME` |
| Dates as strings | `Date` |
| `PayloadMetadata.TransliterationMethod`, a list | One code |
| No payload version | `PayloadMetadata.PayloadVersion`, which `Validate` requires |
| `IntermediaryVasp.Sequence`, a `uint64` | `IntermediaryVASP.Sequence`, an `int64` |

## Helpers

**Ported** works as before, **changed** has a replacement that behaves differently, and **dropped** has no replacement.

| `trisa` | Status | In `ivms` |
|---|---|---|
| `Scan` on the five types above | Changed | Also accepts text, and reads old and new JSON. `NULL` and JSON `null` clear the value, where `trisa` left it unchanged |
| `Value` on the same types | Changed | Value receivers, still storing JSON bytes. A nil pointer is stored as `NULL`, and a `Person` of neither or both kinds is an error |
| `ScanJSON`, `ValueJSON` | Dropped | Use `Scan` and `Value`. For your own types, use `encoding/json` |
| `Names` on natural and legal persons | Changed | Same order. Space around each part of a natural person's name is removed |
| `Person` on natural and legal persons | Changed | Returns a `Person` value rather than a pointer |
| `ParseNaturalPersonNameTypeCode` and the other four `Parse` functions | Changed | Take only a `string`. Numbers are not accepted. `MISC` is rejected for address and legal person name types |
| `MarshalJSON` and `UnmarshalJSON` on messages and codes | Changed | Use `encoding/json`. Codes must match exactly, so `home` and `ADDRESS_TYPE_CODE_HOME` are rejected |
| `Rekey`, `AllowRekeying`, `DisallowRekeying` | Dropped | Use `UnmarshalLegacyJSON`. A global switch changed how every caller in a program decoded |
| `DisallowUnknownFields`, `AllowUnknownFields` | Dropped | Unknown fields are always ignored |
| `Validator` | Ported | |
| `Validate` method on each type | Changed | Checks the JSON schema and constraints C1–C12, so it can reject data that passed before |
| `Validate(v)` function | Dropped | Call `v.Validate()` |

## Code constants

The values are now strings, and some names have changed.

| `trisa` | `ivms` |
|---|---|
| `NaturalPersonAlias`, `Birth`, `Maiden`, `Legal`, `Misc` | `NaturalPersonNameAlias`, `Birth`, `Maiden`, `Legal`, `Misc` |
| `LegalPersonLegal`, `Short`, `Trading` | `LegalPersonNameLegal`, `Short`, `Trading` |
| `LegalPersonMisc` | Dropped: IVMS 101.2023 has no such code |
| `AddressTypeHome`, `Business`, `Geographic` | The same names |
| `AddressTypeMisc` | Dropped: IVMS 101.2023 has no such code |
| `NationalIdentifierARNU`, `CCPT`, `RAID`, `DRLC` | `NationalIdentifierAlienRegistration`, `Passport`, `RegistrationAuthority`, `DriverLicense` |
| `NationalIdentifierFIIN`, `TXID`, `SOCS`, `IDCD` | `NationalIdentifierForeignInvestment`, `Tax`, `SocialSecurity`, `IdentityCard` |
| `NationalIdentifierLEIX`, `MISC` | `NationalIdentifierLEI`, `Misc` |
| `TransliterationMethodARAB`, `ARAN`, `ARMN`, `CYRL` | `TransliterationArabic`, `Persian`, `Armenian`, `Cyrillic` |
| `TransliterationMethodDEVA`, `GEOR`, `GREK`, `HANI` | `TransliterationDevanagari`, `Georgian`, `Greek`, `Han` |
| `TransliterationMethodHEBR`, `KANA`, `KORE`, `THAI`, `OTHR` | `TransliterationHebrew`, `Kana`, `Korean`, `Thai`, `Other` |

Transliteration codes are written in lower case, such as `hani`, as the JSON schema has them.

## Errors

Test for errors with `errors.Is` and `errors.AsType`.

| `trisa` | Status | In `ivms` |
|---|---|---|
| `ErrPersonOneOfViolation` | Changed | `ErrInvalidPerson` |
| `ErrInvalid…TypeCode`, `ErrParse…TypeCode`, and the transliteration pair | Changed | `ErrUnknownCode` |
| `ValidationErrors`, `FieldError` | Changed | A `FieldError` has `Path`, `Rule`, and `Message` fields in place of the `Field` method, and unwraps to an error such as `ErrRequired` |
| `MissingField`, `IncorrectField`, `MaxNText`, `InvalidEnum`, `OneOfMissing`, `OneOfTooMany`, `ValidationError` | Dropped | They built the errors of the old validator. Define your own errors for your own checks |
| `WrappedError`, `Wrap` | Dropped | Use `fmt.Errorf` with `%w` |
