# IVMS

The `go.trisa.dev/ivms` module implements the [IVMS 101.2023 specification](https://intervasp.org), the InterVASP Messaging Standard that VASPs use to send originator and beneficiary information with travel rule transactions. The module is in early development and is built in stages. It currently provides the Go types with JSON serialization, the protocol buffers, the reference data for country and registration authority codes, and the JSON schema with its test data. Validation and conversion between the Go types and the protocol buffers are not yet available.

## Contents

- [Getting started](#getting-started)
- [Go types and JSON](#go-types-and-json)
- [JSON schema bundle](#json-schema-bundle)
- [Protocol buffers](#protocol-buffers)
- [Reference data](#reference-data)
- [Contributing](#contributing)

## Getting started

The module requires Go 1.27 or later. To add it to a project, run:

```
go get go.trisa.dev/ivms@latest
```

Then import it in your code:

```go
import "go.trisa.dev/ivms"
```

The package name is `ivms`. To check that an IVMS 101 message is valid, use the [JSON schema bundle](#json-schema-bundle) with a JSON Schema validator.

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

Two IVMS 101.2023 constraints check values against external code lists that the JSON schema cannot express:

- **Country codes (C3):** `ValidCountryCode` checks an ISO 3166-1 alpha-2 code, and `ValidCountryCodeOrXX` also accepts the unknown-country code `XX`, which `countryOfIssue` and `countryOfResidence` allow. The codes come from the [`go.rtnl.ai/x/country`](https://pkg.go.dev/go.rtnl.ai/x/country) package. Checks are case sensitive, so `us` is not valid.
- **Registration authorities (C10):** `ValidRegistrationAuthority` checks a code such as `RA000553` against the [GLEIF Registration Authorities List](https://www.gleif.org/en/about-lei/code-lists/gleif-registration-authorities-list). The list is embedded in [`data/gleif-ra.txt`](data/gleif-ra.txt).

To refresh the GLEIF list, run this from the root of the repository. It needs network access:

```
go generate .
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
