# Test data

These files are test data for the IVMS 101.2023 package. The schema and examples are copied from
[trisacrypto/ivms101](https://github.com/trisacrypto/ivms101) at commit `fe83442a9a2ef93a754036e10a64cf28abf409b760039ee22c92772844db96cb`, the committed `HEAD` of that repository.

- `ivms101.bundle.json` is the IVMS 101.2023 JSON schema, bundled into one self-contained file.
- `examples/` holds example IVMS 101 messages.
- `LICENSE` is the MIT license of the upstream repository.

One value differs from the upstream repository. The LEI of the originating VASP in `examples/business_example_001.json` has wrong check digits upstream, so it was replaced with one made by `lei.Random()` from [go.trisa.dev/lei](https://github.com/trisacrypto/lei).

Don't edit these files by hand. To update them:

1. In a checkout of `trisacrypto/ivms101`, pick the commit to bundle from and confirm the checkout is clean.
2. Export that commit to a directory outside the schema repository, so the bundle is never written into it:

   ```
   mkdir -p /tmp/ivms101-head && git archive <commit> | tar -x -C /tmp/ivms101-head
   ```

3. In that directory, bundle the schema with the [jsonschema CLI](https://github.com/sourcemeta/jsonschema):

   ```
   cd /tmp/ivms101-head && jsonschema bundle ivms.schema.json --resolve . --extension .schema.json > /tmp/ivms101.bundle.json
   ```

4. Copy `/tmp/ivms101.bundle.json` to `testdata/ivms101.bundle.json`, copy `examples/*.json` and `LICENSE` from the export, and update the commit in this file.
5. Run `go test ./...` in this repository. If `business_example_001.json` fails with `C11`, upstream still has the wrong LEI, so replace it again as described above.

`examples/ivmsvalidator.json` fails schema validation. The upstream README documents that it is a subset of the standard from 21 Analytics, so do not treat it as a valid message.

## Fixtures for this package

`valid/` and `invalid/` are written for this package, so edit them by hand.

Each file in `valid/` is a whole payload that uses a part of IVMS 101.2023: the `TXID` identifier type, the `XX` country code, payload version `101`, and a transfer path of intermediary VASPs.

Each file in `invalid/` is a whole payload that breaks one rule. Its name starts with the rule that `Validate` reports, such as `C11-lei-checksum.json`. Two kinds of file differ:

- The `enum`, `date`, and `oneOf` files are rejected while decoding, so they never reach `Validate`.
- A sequence number with more than 18 digits is also past the end of its path, so `range-sequence.json` breaks C12 too.

To add a file, list what it should fail with in `fixtures_test.go`. The test fails if a file is not listed, or a rule has no file.

## TRISA fixtures

`trisa/` holds data based on what the current `trisa/pkg/ivms101` types write. The identity payload in `identity_payload.pb.json` and `identity_payload.bin` is there so that the generated code in `pb` can be tested for wire compatibility with TRISA nodes. They are not copies of the IVMS 101.2023 schema data. `trisa/deprecations/` keeps the fixtures that TRISA wrote which are not valid IVMS 101.2023, unchanged, because older nodes can send data like them. Don't update those to match a schema change.

The files come from `trisa/pkg/ivms101/testdata/` at commit `dbfd1ae113d8b56aec086225340f360c434a08e3`. Each invalid one is in `trisa/deprecations/` as copied, and has a valid replacement in `trisa/`:

| Fixture | Why TRISA's version is invalid | Replacement in `trisa/` |
|---|---|---|
| `identity_payload.pb.json` | A country name instead of a code; LEIs with wrong checksums; a country of issue and a registration authority on an LEI (C9) | The same file, with `GB`, LEIs made by `lei.Random()`, and empty C9 fields |
| `person_legal_person.json` | An LEI with a wrong checksum (C11) | The same file, with an LEI made by `lei.Random()` |
| `person_both_persons.json` | A person that is both natural and legal | `person_natural_person.json`, which holds only the natural person |

The other JSON files in `trisa/` are copied unchanged:

- `identity_payload.json` and `identity_payload_alt.json` hold one payload, written with the usual keys and with other accepted keys. They test that `UnmarshalLegacyJSON` loads data written by TRISA's types, as the files below do.
- `natural_person.json`, `legal_person.json`, `address.json`, `person_natural_person.json`, and `national_identification.json` each hold one value of that type.

`identity_payload.bin` is the binary encoding of the `identity_payload.pb.json` beside it, made with TRISA's own types. It was built by a small scratch program outside both repositories that calls `protojson.Unmarshal` into `ivms101.IdentityPayload` and then `proto.Marshal` (with `Deterministic` set), at the commit above. To regenerate a binary fixture, rebuild it from the same TRISA commit with that program.
