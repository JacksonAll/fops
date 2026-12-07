#!/usr/bin/env bash
# Build the single-file delivery tarball, fops-<version>.tar.gz:
#
#   fops-<version>/
#     README-FIRST.md               reviewer guide
#     fops_<version>_amd64.deb      packages
#     fops_<version>_arm64.deb
#     SHA256SUMS                    checksums (+ Sigstore bundle when signed)
#     try-in-docker.sh              try the package without a Debian machine
#     source/                       the full git repository, history and tags
#     ci-evidence/                  test, coverage, scan, install, SBOM, provenance
#
# usage: make-dist.sh <goreleaser-dist-dir> <out-dir> [evidence-source-dir...]
#
# The version is taken from the .deb file names in the dist directory.
set -euo pipefail

dist="${1:?usage: $0 <dist-dir> <out-dir> [evidence-source-dir...]}"
out="${2:?usage: $0 <dist-dir> <out-dir> [evidence-source-dir...]}"
shift 2
evidence_sources=("$@")

root="$(cd "$(dirname "$0")/.." && pwd)"
scripts="$root/scripts"

# sha256sum on Linux, shasum on macOS; same arguments and output format.
sha256() {
	if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi
}

shopt -s nullglob
debs=("$dist"/fops_*_amd64.deb)
[ ${#debs[@]} -eq 1 ] || {
	echo "expected exactly one fops_*_amd64.deb in $dist" >&2
	exit 1
}
version="$(basename "${debs[0]}" _amd64.deb)"
version="${version#fops_}"

name="fops-$version"
stage="$out/$name"
mkdir -p "$out"
if [ -e "$stage" ]; then
	echo "$stage already exists; remove it first" >&2
	exit 1
fi
mkdir -p "$stage"

echo "==> Packages and checksums ($version)"
for arch in amd64 arm64; do
	cp "$dist/fops_${version}_${arch}.deb" "$stage/"
done
cp "$dist/SHA256SUMS" "$stage/"
if [ -f "$dist/SHA256SUMS.sigstore.json" ]; then
	cp "$dist/SHA256SUMS.sigstore.json" "$stage/"
fi
(cd "$stage" && sha256 --ignore-missing -c SHA256SUMS)

echo "==> Reviewer files"
commit="$(git -C "$root" rev-parse HEAD)"
sed -e "s/@VERSION@/$version/g" -e "s/@COMMIT@/$commit/g" \
	"$root/packaging/delivery/README-FIRST.md" >"$stage/README-FIRST.md"
cp "$scripts/try-in-docker.sh" "$stage/"
chmod +x "$stage/try-in-docker.sh"

echo "==> Source with full git history"
git clone --quiet --no-local "$root" "$stage/source"
git -C "$stage/source" remote set-url origin https://github.com/JacksonAll/fops.git
if git -C "$root" rev-parse -q --verify "refs/tags/v$version" >/dev/null; then
	# Check out the release as a local main branch, so `git log` just works.
	git -C "$stage/source" switch --quiet --force-create main "v$version"
fi
git -C "$stage/source" log --oneline -1

echo "==> CI evidence"
if [ ${#evidence_sources[@]} -gt 0 ]; then
	"$scripts/collect-evidence.sh" "$stage/ci-evidence" "${evidence_sources[@]}"
	(cd "$root" && "$scripts/pipeline-summary.sh" "$stage/ci-evidence")
else
	echo "no evidence sources given; ci-evidence/ omitted"
fi

echo "==> Tarball"
tar -C "$out" -czf "$out/$name.tar.gz" "$name"
(cd "$out" && sha256 "$name.tar.gz" | tee "$name.tar.gz.sha256")
echo "wrote $out/$name.tar.gz ($(du -h "$out/$name.tar.gz" | cut -f1))"
