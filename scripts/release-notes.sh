#!/usr/bin/env bash
# Print the CHANGELOG.md section for one version, for use as GitHub Release
# notes. Fails if the version has no section, so a release cannot go out
# without a changelog entry.
#
# usage: release-notes.sh <version>      e.g. release-notes.sh 1.0.0
set -euo pipefail

version="${1:?usage: $0 <version>}"
version="${version#v}"
changelog="$(dirname "$0")/../CHANGELOG.md"

section() {
	awk -v v="$1" '
		/^## \[/ { if (found) exit; if (index($0, "## [" v "]") == 1) { found = 1; next } }
		found { print }
	' "$changelog"
}

notes="$(section "$version")"
# A pre-release (1.0.0-rc.1) uses the notes of the release it leads up to.
if [ -z "${notes//[[:space:]]/}" ] && [ "$version" != "${version%%-*}" ]; then
	notes="$(section "${version%%-*}")"
fi

if [ -z "${notes//[[:space:]]/}" ]; then
	echo "CHANGELOG.md has no '## [$version]' section" >&2
	exit 1
fi
printf '%s\n' "$notes"
