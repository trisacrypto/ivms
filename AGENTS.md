# Project Overview & Stack

- A Go module, `go.trisa.dev/ivms`, that implements the IVMS 101.2023 (InterVASP Messaging Standard) data model for travel rule messages.
- Language: Go 1.27+ (see `go.mod` for the exact version; CI uses the same version via `go-version-file`).
- Layout: the root package `ivms` holds the public API. `proto/ivms101/` holds the protocol buffer definitions and `pb/` the Go code generated from them. `data/` holds embedded reference data, refreshed by `internal/refresh`. `testdata/` holds the IVMS 101.2023 schema bundle, examples, and TRISA wire compatibility fixtures.
- The JSON schema comes from `trisacrypto/ivms101`. Don't hand-edit files in `testdata/`; rebuild them as described in `testdata/README.md`.
- The JSON schema (`testdata/ivms101.bundle.json`) overrides the protocol buffers. Where they disagree, or when in doubt, take field names, types, and cardinality in the Go structs from the schema, and handle the difference in the protocol buffer conversion.

## Commands

- Test all: `go test -race ./...`
- Lint & format: `staticcheck ./...` and `gofmt -s -w .`
- Build: `go build ./...`
- Generate protocol buffer code: `go generate ./pb/`, which needs `protoc` 37.1 and `protoc-gen-go` v1.36.12 on `PATH`.
- Refresh the GLEIF Registration Authorities list: `go generate .`, which needs network access. Commit the changed `data/gleif-ra.txt`; CI fails if it is out of date.
- Tidy modules: `go mod tidy`
- Spellcheck: `cspell`, or `npx cspell <files>` to check only the files you changed.
- Vulnerability scan: `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`
- Lint workflows: `actionlint .github/workflows/*.yaml`
- CI is defined in `.github/workflows` and runs the lint and test commands above.

## Go Conventions

- Always pass `context.Context` as the first parameter in I/O or network functions.
- Use `any` instead of `interface{}`.
- Do not use `errors.New` inside of functions, instead define errors as variables in an `errors.go` file and return the variable.
- Update this file when project conventions change.
- Use `strings.SplitSeq` instead of `strings.Split`

## Protocol Buffers

- The Go code in `pb/` is generated. Don't edit `pb/*.pb.go` by hand: change the `.proto` files in `proto/ivms101`, then run `go generate ./pb/` and commit the regenerated files with the change.
- Protocol buffer changes must be additive, because TRISA nodes already exchange these messages. Never renumber or remove a field or enum value; deprecate it instead, as `customer_number` is.

## Testing Rules

- Co-locate unit tests (`*_test.go`) next to implementation files.
- Prefer table-driven tests using `t.Run` subtests.
- Add a regression test for every bug fix when practical.
- Use "github.com/stretchr/testify/require" for assertion statements in tests.
- Every require assertion must have a message explaining why the assertion is needed or what the assertion is testing for.
- If a test suite defines hooks, testify silently ignores hooks whose names don't exactly match its interfaces (e.g. `SetupSubTest`, `TearDownSuite`). Add a compile-time assertion for every hook a suite defines, e.g. `var _ suite.SetupSubTest = (*myTestSuite)(nil)`.

## Documentation

- Write the acronym TRISA and VASP in uppercase in prose, comments, and documentation. Use lowercase `trisa` and `vasp` only in code, such as import paths, module names, package names, and identifiers.
- Use `cspell` to ensure spelling is correct; maintain the `cspell.json` file for
  correct spellings of words or variable names that `cspell` does not recognize.
- Lists in `cspell.json` should be ordered alphabetically.
- Use the `readable-prose` skill for creating documentation if available.

# PR Instructions

- If working on a Shortcut story, make sure the branch is `sc-XXXX/feature` where XXXX is the story number and feature is a slugified short description of the feature.
- If working on a Shortcut story, make sure `FIXES SC-XXXX` is in the body of the git commit message.
- If working on a Shortcut story, make sure it is added to the current sprint and assigned an owner if it doesn't have one, and move it to the "Working on it" column in Shortcut. Ensure all stories being worked on have an effort estimate of 1, 2, 3, 5, 8, or 13 points.
- Use conventional commits to describe the type of change, prefix the PR title with [FEAT] for features or [FIX] for bug fixes. You can also use the [CHORE], [DOCS], [STYLE], [REFACTOR], [PERF], and [TEST] prefixes where appropriate.
- Always run `staticcheck ./...` and `go test -race ./...` before committing.

## Git and attribution

- Don't commit or push unless asked. The `next-step` skill commits and pushes a step only after the user approves it by saying "next step"; otherwise wait for an explicit request.
- Stage files by name, not with `git add -A`.
- Never add attribution to commits, pull requests, or drafted text. That means no "Generated with ..." footers and no Co-Authored-By trailers.
- Never commit secrets such as `.env` files or local `*.db` databases.

# Improve these instructions

Suggest improvements only when a task reveals a concrete, reusable gap or conflict. Explain the proposed change and ask before editing unless already requested. Otherwise stay silent: do not announce "no improvements," invent suggestions, or repeat guidance already captured here. Keep this general so that any local or remote agent can use it as a reference, no matter the provider.
