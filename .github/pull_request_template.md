## Scope

<!-- What this PR changes and why. Link the story with "Fixes SC-XXXX". -->

Fixes SC-XXXX

## Changes

-

## Testing

<!-- The commands you ran and what they covered. -->

- [ ] `gofmt -s -l .` prints nothing
- [ ] `go test -race ./...` passes
- [ ] `staticcheck ./...` passes
- [ ] `cspell "**/*"` passes
- [ ] If a `.proto` file changed, `go generate ./pb/` leaves `pb/` unchanged

## Checklist

- [ ] Tests cover the change
- [ ] Protocol buffer changes are additive, and the regenerated `pb/` code is committed
- [ ] README, AGENTS.md, and testdata/README.md are updated where the change affects them
