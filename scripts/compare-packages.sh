#!/usr/bin/env bash
# Check that the .deb packages being released are byte-identical to the ones
# CI install-tested, by comparing their lines in two SHA256SUMS files. Builds
# are reproducible, so any difference means something changed between the
# tested build and the released one.
#
# usage: compare-packages.sh <tested/SHA256SUMS> <released/SHA256SUMS>
set -euo pipefail

tested="${1:?usage: $0 <tested/SHA256SUMS> <released/SHA256SUMS>}"
released="${2:?usage: $0 <tested/SHA256SUMS> <released/SHA256SUMS>}"

debs() { grep '\.deb$' "$1" | sort; }

if ! diff <(debs "$tested") <(debs "$released"); then
	echo "FAIL: released packages differ from the packages CI tested" >&2
	exit 1
fi
echo "OK: released packages are byte-identical to the tested ones:"
debs "$released"
