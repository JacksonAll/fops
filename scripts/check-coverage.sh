#!/usr/bin/env bash
# Fail if total statement coverage in a Go cover profile is below a threshold.
#
# usage: check-coverage.sh <coverage.out> <minimum-percent>
set -euo pipefail

profile="${1:?usage: $0 <coverage.out> <minimum-percent>}"
minimum="${2:?usage: $0 <coverage.out> <minimum-percent>}"

# The last line of `go tool cover -func` is: "total:  (statements)  91.3%"
total="$(go tool cover -func="$profile" | awk '/^total:/ { sub(/%/, "", $NF); print $NF }')"

if awk -v t="$total" -v m="$minimum" 'BEGIN { exit !(t + 0 < m + 0) }'; then
	echo "FAIL: coverage ${total}% is below the ${minimum}% minimum" >&2
	exit 1
fi
echo "OK: coverage ${total}% (minimum ${minimum}%)"
