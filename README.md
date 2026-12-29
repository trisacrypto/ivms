# IVMS

The `go.trisa.dev/ivms` module implements the [IVMS 101.2023 specification](https://intervasp.org), the InterVASP Messaging Standard that VASPs use to send originator and beneficiary information with travel rule transactions. It currently provides the Go types with JSON and MsgPack serialization, validation against the JSON schema and the IVMS 101.2023 constraints C1–C12, the protocol buffers and conversion to and from them, storage in SQL databases, loading of data written by TRISA's `pkg/ivms101`, the reference data for country and registration authority codes, and the JSON schema with its test data.

An agentic conformance audit against the PDF version of the specification was conducted and can be found in [CONFORMANCE.md](CONFORMANCE.md). As we continue to seek clarification from the specification on those findings, we will update the codebase to match. Please open an issue if there are any findings or conformance requirements that are blocking your development.

## Contents

- [Getting started](#getting-started)
- [Go types and JSON](#go-types-and-json)
- [Validation](#validation)
- [MsgPack](#msgpack)
- [Converting to protocol buffers](#converting-to-protocol-buffers)
- [Names and codes](#names-and-codes)
- [Storing in a database](#storing-in-a-database)
- [Differences from IVMS 101 (2020)](#differences-from-ivms-101-2020)
- [Migrating from TRISA](#migrating-from-trisa)
- [Benchmarks](#benchmarks)
- [JSON schema bundle](#json-schema-bundle)
- [Protocol buffers](#protocol-buffers)
- [Reference data](#reference-data)
- [Contributing](#contributing)

## Getting started

The module requires Go 1.27.5 or later. To add it to a project, run:

```
go get go.trisa.dev/ivms@latest
```

Then import it in your code:

```go
import "go.trisa.dev/ivms"
```

The package name is `ivms`. Its API documentation and examples are on [pkg.go.dev](https://pkg.go.dev/go.trisa.dev/ivms).

## Go types and JSON

`IdentityPayload` is a whole IVMS 101.2023 message. Encode and decode it with `encoding/json`:

```go
var payload ivms.IdentityPayload
if err := json.Unmarshal(message, &payload); err != nil {
	return err
}

person := payload.Originator.OriginatorPersons[0].NaturalPerson
```

A `Person` holds either a `NaturalPerson` or a `LegalPerson`, so check which one is set before you use it. The example above assumes a natural person.

The JSON field names come from the [JSON schema](#json-schema-bundle), which takes precedence where it differs from the protocol buffers. Decoding returns an error for:

- a code that is not on its code list (`ErrUnknownCode`);
- a date that is not a real day written as `YYYY-MM-DD` (`ErrInvalidDate`);
- a person that is not exactly one of a natural or legal person (`ErrInvalidPerson`).

Decoding does not otherwise validate a message. It ignores fields it does not know, matches field names without regard to case, and accepts missing required fields. Encoding does not validate either, apart from checking each `Person` and the year of each date.

## Validation

Call `Validate` to check a payload, or any part of one, after you decode or build it:

```go
if err := payload.Validate(); err != nil {
	if failures, ok := errors.AsType[ivms.ValidationErrors](err); ok {
		for _, failure := range failures {
			fmt.Println(failure.Path, failure.Rule, failure.Message)
		}
	}
	return err
}
```

Every failure is reported, not only the first. Each one has:

- the path to the value, using the JSON schema names, such as `originator.originatorPerson[0].naturalPerson.name.nameIdentifier[1].primaryIdentifier`;
- the rule it broke: a JSON schema keyword such as `required` or `maxLength`, or a constraint code such as `C1`;
- a message.

Use `errors.Is` to test for a kind of failure, such as `ivms.ErrRequired` or `ivms.ErrTooLong`.

`Validate` checks what the keywords of the [JSON schema](#json-schema-bundle) state: required values, text formats and lengths, code lists, list sizes and repeated items, and that a person is exactly one kind.

### Constraints

`Validate` also checks the numbered constraints of IVMS 101.2023. The schema describes most of them only in its comments, so a message can pass the schema and still fail `Validate`.

| Code | Requirement | Error |
|---|---|---|
| C1 | A natural person originator has an address, a customer or national identification, or a date and place of birth | `ErrOriginatorInformation` |
| C2 | A date of birth is before the current date in UTC | `ErrDateNotPast` |
| C3 | A country code is assigned by ISO 3166-1. `countryOfIssue`, `countryOfResidence`, and `countryOfRegistration` also accept `XX`, for an unknown country | `ErrUnknownCountry` |
| C4 | A legal person originator has a `GEOG` address, or a customer or national identification | `ErrOriginatorInformation` |
| C5 | A legal person has a name of type `LEGL` in `nameIdentifier` | `ErrNoLegalName` |
| C6 | A natural person has a name of type `LEGL` in `nameIdentifier` | `ErrNoLegalName` |
| C7 | A legal person's national identifier has type `RAID`, `MISC`, `LEIX`, or `TXID` | `ErrLegalPersonIdentification` |
| C8 | An address has either address lines, or a street name with a building name or number, but not both | `ErrInvalidAddress` |
| C9 | A legal person's national identifier has no `countryOfIssue`. It has a `registrationAuthority` unless its type is `LEIX`, which must not have one | `ErrLegalPersonIdentification` |
| C10 | A registration authority is on the [GLEIF list](#reference-data) | `ErrUnknownAuthority` |
| C11 | A legal person's `LEIX` identifier is a valid LEI | `ErrInvalidLEI` |
| C12 | The `sequence` numbers of a transfer path run from zero with no gaps or repeats, in any order | `ErrInvalidSequence` |

Each constraint has a `Rule`, such as `ivms.RuleC2`. Some share an error, so compare the `Rule` of a failure to tell them apart:

```go
for _, failure := range failures {
	if failure.Rule == ivms.RuleC9 {
		// ...
	}
}
```

C1 and C4 apply only to originators, so `Originator.Validate` checks them and `Person.Validate` does not. C7, C9, and C11 apply to every legal person, including VASPs, but not to a `NationalIdentification` validated on its own.

C11 is checked by [`go.trisa.dev/lei`](https://github.com/trisacrypto/lei), which verifies the length, characters, and checksum, and requires the last two characters to be digits. It does not look up whether the LEI is active in the Global LEI Index.

Because decoding cannot tell an empty optional value from a missing one, `Validate` accepts a message with `"secondaryIdentifier": ""`, which the schema rejects. Encoding the payload again leaves the empty value out.

## MsgPack

Every type in a payload also encodes to and decodes from MsgPack:

```go
message, err := payload.MarshalMsg(nil)
if err != nil {
	return err
}

var decoded ivms.IdentityPayload
if _, err := decoded.UnmarshalMsg(message); err != nil {
	return err
}
```

To write to or read from a stream, use `msgp.Encode` and `msgp.Decode` from `github.com/tinylib/msgp/msgp`.

A MsgPack message has the same shape as the JSON one: maps keyed by the JSON schema field names, codes and dates as strings, and empty optional fields left out. Decoding checks codes, dates, and each `Person` as JSON decoding does, returning the same errors. Unlike JSON, field names must match exactly, including case.

A MsgPack list starts with its number of items, so decoding refuses a list of more than 10,000 items with `msgp.ErrLimitExceeded` instead of making room for whatever a short message claims. JSON and protocol buffers have no such limit, and nor does encoding. To read a stream from a source you don't trust with `DecodeMsg`, also limit the length of text on the reader, which otherwise makes room for the length that the message claims:

```go
reader := msgp.NewReader(stream)
reader.SetMaxStringLength(4096)
err := decoded.DecodeMsg(reader)
```

`UnmarshalMsg` does not need this, because it never reads past the message that it is given.

The methods are generated by [`tinylib/msgp`](https://github.com/tinylib/msgp). We chose it over the reflection-based [`vmihailenco/msgpack`](https://github.com/vmihailenco/msgpack) because generated code avoids reflection, which should make it faster, and because `msgp` has had more recent releases. Both would have needed custom code for dates and `Person`. The cost of `msgp` is a large generated file, `msgp_gen.go`, that must be regenerated when the types change, and extra code to check the code lists.

## Converting to protocol buffers

To send a message over gRPC, for example to a TRISA node, convert it to the types in the [`pb` package](#protocol-buffers). Every payload type has a `Proto` method that returns its message, and a `FromProto` method that reads one:

```go
message, err := payload.Proto()
if err != nil {
	return err
}

var decoded ivms.IdentityPayload
if err := decoded.FromProto(message); err != nil {
	return err
}
```

`FromProto` replaces the whole value, or leaves it unchanged on an error. Errors name the field, such as `originator: originatorPerson[0]: naturalPerson: name: ...`.

Conversion returns an error rather than drop data:

- a code or enum value with no counterpart (`ErrUnknownCode`), including a required code left empty. Legal person name types and address types have no code for the enum value `0`, so a message that leaves either one unset cannot be read;
- an invalid date (`ErrInvalidDate`);
- a `Person` with both a natural and a legal person (`ErrInvalidPerson`);
- account numbers on a party that has no person (`ErrNoPerson`);
- two or more transliteration methods, or a legal person whose `customer_identification` and `customer_number` differ (`ErrConflictingValues`);
- a negative sequence, or one too large for an `int64` (`ErrInvalidSequence`).

The protocol buffers predate IVMS 101.2023 in places, so some values move:

| Value | Reading a message | Writing a message |
|---|---|---|
| Account numbers | Those on `Originator` and `Beneficiary` are moved to the first person | Written on each person only |
| Legal person identification | `customer_identification`, or else the deprecated `customer_number` | `customer_identification` only |
| Payload version | A missing version is read as `101` | Required |

A node that reads account numbers only from `Originator` and `Beneficiary`, or only `customer_number`, will not see those values in messages written by this package.

Empty parts are left unset. A VASP with nothing in it is read as `nil`, and a `Person` with neither kind converts to an empty message, though it cannot be encoded as JSON or MsgPack. Conversion does not otherwise validate a message, or correct values such as a country name where a code belongs.

## Names and codes

`Names` returns every name of a natural or legal person: the main names, then the local ones, then the phonetic ones. A natural person's name is the secondary identifier followed by the primary identifier, whatever the locale. `Person` wraps either kind of person in a `Person`.

For input that is less exact than a message, such as a form or a spreadsheet, the `Parse` functions accept a code in any case:

```go
code, err := ivms.ParseAddressTypeCode("home") // ivms.AddressTypeHome
```

## Storing in a database

`IdentityPayload`, `Person`, `NaturalPerson`, `LegalPerson`, and `Address` implement `sql.Scanner` and `driver.Valuer`, so you can use them as query arguments and scan destinations:

```go
if _, err := db.ExecContext(ctx, "INSERT INTO records (payload) VALUES (?)", payload); err != nil {
	return err
}

var stored ivms.IdentityPayload
err := db.QueryRowContext(ctx, "SELECT payload FROM records").Scan(&stored)
```

They are stored as JSON bytes. A nil pointer is stored as `NULL`, and scanning `NULL` clears the value. Storing does not validate, and scanning uses the same lenient loading as [`UnmarshalLegacyJSON`](MIGRATION.md#loading-stored-data), which replaces some values, such as a `MISC` address type.

## Differences from IVMS 101 (2020)

This module implements IVMS 101.2023, which updates the model that was published in May 2020. These are the differences in the data model from the 2020-based protocol buffers in TRISA's `pkg/ivms101`:

| Element | IVMS 101 (2020) | IVMS 101.2023 |
|---|---|---|
| `payloadMetadata.payloadVersion` | Not present | Required: `101` or `101.2023` |
| `accountNumber` | On the originator and the beneficiary | On each person |
| A legal person's customer identifier | `customerNumber` | `customerIdentification`, the same name a natural person uses |

A payload written for the 2020 model therefore has no version, and `Validate` rejects it until you set one. [`FromProto`](#converting-to-protocol-buffers) and [loading stored data](MIGRATION.md#loading-stored-data) read a missing version as `101` and move the other two values to their new places.

The table is not a list of every change to the text of the standard. [CONFORMANCE.md](CONFORMANCE.md) records where this module differs from IVMS 101.2023.

## Migrating from TRISA

To move from `github.com/trisacrypto/trisa/pkg/ivms101`, follow the [migration guide](MIGRATION.md). Don't decode stored `trisa` JSON with `json.Unmarshal`: it returns no error and loses the originator and beneficiary. Use `UnmarshalLegacyJSON` or `Scan`.

## Benchmarks

These figures are for a typical payload, the first business example. They are the medians of five runs on an Apple M1 Max with Go 1.27.4. JSON uses `encoding/json`. The protocol buffer figures include conversion from and to the Go types, so that all three start and end with the same values.

| Operation | JSON | MsgPack | Protocol buffers |
|---|---|---|---|
| Encode time | 4,032 ns | 480 ns | 1,943 ns |
| Encode allocations | 10 (2,178 B) | 1 (1,792 B) | 31 (2,360 B) |
| Decode time | 6,897 ns | 1,076 ns | 2,707 ns |
| Decode allocations | 25 (1,401 B) | 48 (1,576 B) | 60 (3,504 B) |
| Encoded size | 995 bytes | 846 bytes | 238 bytes |

MsgPack is the fastest to encode and decode. Protocol buffers are the smallest, because they send field numbers instead of field names.

To run the benchmarks on your own machine:

```
go test -run '^$' -bench . .
```

## JSON schema bundle

The IVMS 101.2023 JSON schema is split across several files that reference each other. The bundle, [`testdata/ivms101.bundle.json`](testdata/ivms101.bundle.json), combines them into one self-contained schema. It is copied from [trisacrypto/ivms101](https://github.com/trisacrypto/ivms101) at a pinned commit, and [testdata/README.md](testdata/README.md) describes how it was built and how to update it.

To validate an IVMS 101 JSON message against the bundle, install the [jsonschema CLI](https://github.com/sourcemeta/jsonschema) and run:

```
jsonschema validate testdata/ivms101.bundle.json message.json
```

The bundle needs no `--resolve` option, because it has no external references. `jsonschema` reports `1 validated, 1 passed, 0 failed` when the message is valid. Add `--verbose` to see per-file results when you validate several files.

The examples in [`testdata/examples`](testdata/examples) are sample messages for the schema. `ivmsvalidator.json` is a subset of the standard from 21 Analytics and fails validation, as the upstream README documents.

## Protocol buffers

The `pb` package holds the Go code generated from the IVMS 101 protocol buffer definitions in [`proto/ivms101`](proto/ivms101). Its proto package is `ivms101`, the same as the package in TRISA's `pkg/ivms101`, so the wire format and the `type.googleapis.com/ivms101.IdentityPayload` type URL match what TRISA nodes already exchange. Every change to the protos is additive: field numbers and enum values are never renumbered or removed.

### Registry conflict with TRISA

Protobuf registers each message and enum under its full name. Both `go.trisa.dev/ivms/pb` and `github.com/trisacrypto/trisa/pkg/ivms101` register the names `ivms101.*`, so a program that links both packages panics at start-up with `file "ivms101/enum.proto" is already registered`. Don't import both packages into the same binary. Use `pb` for new code, and move code that still uses `pkg/ivms101` to `pb` rather than importing both.

### Generating the code

Regenerate the code after changing a `.proto` file, from the root of this repository:

```
go generate ./pb/
```

This needs `protoc` 37.1 and `protoc-gen-go` v1.36.12 on your `PATH`. CI regenerates the code and fails if the committed files in `pb` differ.

## Reference data

`Validate` uses two external code lists for the constraints that the JSON schema cannot express. You can also check a single value yourself:

- **Country codes (C3):** `ValidCountryCode` checks an ISO 3166-1 alpha-2 code, and `ValidCountryCodeOrXX` also accepts the unknown-country code `XX`. The codes come from the [`go.rtnl.ai/x/country`](https://pkg.go.dev/go.rtnl.ai/x/country) package. Checks are case sensitive, so `us` is not valid.
- **Registration authorities (C10):** `ValidRegistrationAuthority` checks a code such as `RA000553` against the [GLEIF Registration Authorities List](https://www.gleif.org/en/about-lei/code-lists/gleif-registration-authorities-list). The list is embedded in [`data/gleif-ra.txt`](data/gleif-ra.txt), so an authority that GLEIF adds later fails validation until you upgrade to a release that has it.

To refresh the GLEIF list, run this from the root of the repository. It needs network access:

```
go generate -run refresh .
```

The command downloads the current release, records its source URL and retrieval date in the file, and rewrites the file only when the codes or the source change. Commit the changed file in its own pull request. CI runs the same command and fails when `data/` changes, so the committed list stays current.

## Contributing

Run the checks in this order before you commit:

```
gofmt -s -w .
staticcheck ./...
go test -race ./...
cspell "**/*"
```

[AGENTS.md](AGENTS.md) describes the project's conventions for code, tests, documentation, and pull requests.
