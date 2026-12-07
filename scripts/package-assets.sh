#!/usr/bin/env bash
# Generate the files the .deb installs besides the binary, into build/:
#   - shell completions (bash, zsh, fish), produced by fops itself
#   - the gzipped man page and changelog (Debian policy requires gzip -9n:
#     -n omits the timestamp so the output is reproducible)
#
# Called by GoReleaser's before-hooks; safe to run by hand.
set -euo pipefail
cd "$(dirname "$0")/.."

out=build
rm -rf "$out"
mkdir -p "$out/completions" "$out/man" "$out/doc"

for shell in bash zsh fish; do
	go run ./cmd/fops completion "$shell" >"$out/completions/fops.$shell"
done

gzip -9n -c man/fops.1 >"$out/man/fops.1.gz"
gzip -9n -c CHANGELOG.md >"$out/doc/changelog.gz"

echo "package assets written to $out/"
