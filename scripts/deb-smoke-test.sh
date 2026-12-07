#!/usr/bin/env bash
# Install-test the fops .deb inside a clean Debian/Ubuntu container, then
# remove it again. Run as root inside the container, e.g. via `make test-deb`.
#
# usage: deb-smoke-test.sh <path/to/fops.deb> [integration.test binary]
#
# If an integration test binary is given (built by `make test-deb`), the
# full integration suite also runs against the installed /usr/bin/fops.
set -euo pipefail

deb="${1:?usage: $0 <fops.deb> [integration.test]}"
integration="${2:-}"
export DEBIAN_FRONTEND=noninteractive

step() { printf '\n==> %s\n' "$*"; }
fail() {
	echo "FAIL: $*" >&2
	exit 1
}

step "System"
# shellcheck source=/dev/null
. /etc/os-release
echo "$PRETTY_NAME ($(dpkg --print-architecture))"

step "Prepare the image"
# Docker's Debian/Ubuntu images configure dpkg to skip /usr/share/man to save
# space. Undo that so we can check the man page installs like on a real system.
for cfg in /etc/dpkg/dpkg.cfg.d/docker /etc/dpkg/dpkg.cfg.d/excludes; do
	if [ -f "$cfg" ]; then mv "$cfg" "$cfg.disabled"; fi
done
apt-get update -qq
apt-get install -y -qq --no-install-recommends man-db >/dev/null
# Minimized Ubuntu images also divert /usr/bin/man to a stub that only prints
# a notice (installing man-db puts the real one at /usr/bin/man.REAL).
# Restore it, as Ubuntu's own `unminimize` does.
if [ -e /usr/bin/man.REAL ]; then
	mv /usr/bin/man /usr/bin/man.minimized-stub
	dpkg-divert --quiet --remove --rename /usr/bin/man
fi

step "Install $(basename "$deb")"
apt-get install -y "$deb"
dpkg -s fops | grep -E '^(Package|Version|Architecture|Status):'
dpkg -L fops

step "Binary is statically linked"
ldd_out="$(ldd /usr/bin/fops 2>&1 || true)"
echo "$ldd_out"
grep -Eq 'not a dynamic executable|statically linked' <<<"$ldd_out" || fail "fops is dynamically linked"

step "Commands"
fops --version
work="$(mktemp -d)"
cd "$work"
fops create a.txt --text 'hello '
fops create b.txt --text 'world'
fops copy a.txt a-copy.txt
cmp a.txt a-copy.txt
fops combine a.txt b.txt ab.txt
[ "$(cat ab.txt)" = "hello world" ] || fail "combine produced '$(cat ab.txt)'"
set +e
fops create a.txt 2>/dev/null
code=$?
set -e
[ "$code" -eq 3 ] || fail "create on an existing file exited $code, want 3"
for f in a.txt b.txt a-copy.txt ab.txt; do fops delete "$f"; done
[ -z "$(ls -A)" ] || fail "files left after delete: $(ls -A)"
echo "create, copy, combine, delete: ok"

if [ -n "$integration" ]; then
	step "Integration suite against the installed /usr/bin/fops"
	FOPS_BIN=/usr/bin/fops "$integration" -test.v -test.count=1 | grep -E '^(--- |PASS|FAIL|ok)'
fi

step "Man page"
man -w fops
manpage="$(man -P cat fops 2>/dev/null)"
grep -q 'atomic' <<<"$manpage" || fail "man fops did not render"
echo "man fops: ok"

step "Shell completions"
for f in /usr/share/bash-completion/completions/fops \
	/usr/share/zsh/vendor-completions/_fops \
	/usr/share/fish/vendor_completions.d/fops.fish; do
	[ -s "$f" ] || fail "missing $f"
	echo "$f"
done

step "Remove"
apt-get remove -y fops
hash -r # forget the cached location of fops from the runs above
[ ! -e /usr/bin/fops ] || fail "/usr/bin/fops left after removal"
if command -v fops >/dev/null; then fail "fops still on PATH after removal"; fi
[ ! -e /usr/share/man/man1/fops.1.gz ] || fail "man page left after removal"

printf '\nPASS: %s on %s (%s)\n' "$(basename "$deb")" "$PRETTY_NAME" "$(dpkg --print-architecture)"
