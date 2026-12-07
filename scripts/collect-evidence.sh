#!/usr/bin/env bash
# Gather pipeline outputs (test reports, coverage, scan results, install
# logs, SBOMs, provenance) from one or more directories into an organized
# ci-evidence/ directory for the delivery tarball.
#
# usage: collect-evidence.sh <out-dir> <source-dir>...
#
# In CI the sources are the downloaded workflow artifacts; locally they are
# reports/ and dist/. Files are matched by name, so the layout of the
# sources does not matter.
set -euo pipefail

out="${1:?usage: $0 <out-dir> <source-dir>...}"
shift
[ $# -gt 0 ] || {
	echo "usage: $0 <out-dir> <source-dir>..." >&2
	exit 1
}

mkdir -p "$out"/{tests,lint,security,install-tests,sbom,provenance}

# collect <dest-subdir> <find -name pattern>...
collect() {
	local dest="$1"
	shift
	local args=()
	for pattern in "$@"; do
		args+=(-o -name "$pattern")
	done
	find "${sources[@]}" -type f \( -false "${args[@]}" \) -print0 2>/dev/null |
		while IFS= read -r -d '' f; do cp "$f" "$out/$dest/"; done
}

sources=("$@")
collect tests 'junit-*.xml' 'coverage.html' 'coverage.out' 'coverage-summary.txt'
collect lint 'lint-checkstyle.xml'
collect security 'govulncheck.txt'
collect install-tests 'install-test-*.log'
collect sbom '*.sbom.json'
collect provenance '*.intoto.jsonl' 'provenance*.json*'

# Drop empty categories so the tarball only shows what was produced.
find "$out" -mindepth 1 -type d -empty -delete

echo "evidence collected in $out:"
(cd "$out" && find . -type f | sort | sed 's|^\./|  |')
