#!/usr/bin/env bash
# Summarizes a Go coverage profile as a Markdown table, leaving out generated
# files, and fails if the coverage of the root package is below the minimum.
#
# Usage: coverage.sh PROFILE, where PROFILE is made with
# go test -coverprofile=PROFILE ./...
set -euo pipefail

profile=${1:?usage: coverage.sh PROFILE}
minimum=85
module=$(go list -m)

# Profile lines start with the import path of their file, so this turns each
# generated file into the start of its lines.
generated=$(git ls-files '*.go' |
    xargs grep -lE '^// Code generated .* DO NOT EDIT\.$' |
    sed "s|^|$module/|; s|\$|:|")

# Each line after the first is "file:range statements count".
packages=$(tail -n +2 "$profile" |
    grep -vF "$generated" |
    awk '{
        split($1, location, ":")
        name = location[1]
        sub(/\/[^\/]*$/, "", name)
        total[name] += $2
        if ($3 > 0) covered[name] += $2
    }
    END {
        for (name in total)
            printf "%s %d %d %.1f\n", name, covered[name], total[name], 100 * covered[name] / total[name]
    }' |
    sort)

echo "## Test coverage"
echo
echo "Generated files are left out."
echo
echo "| Package | Statements covered | Coverage |"
echo "|---|---|---|"
awk '{ printf "| `%s` | %d of %d | %s%% |\n", $1, $2, $3, $4 }' <<<"$packages"

# The counts are compared, so that rounding cannot let a low coverage pass.
if ! awk -v root="$module" -v minimum="$minimum" \
    '$1 == root { found = 1; low = 100 * $2 < minimum * $3 } END { exit !found || low }' <<<"$packages"; then
    echo "Coverage of $module is below $minimum%." >&2
    exit 1
fi
