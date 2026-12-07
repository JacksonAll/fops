#!/usr/bin/env bash
# Open a shell in a throwaway Debian container with fops installed from a
# local .deb. Useful on macOS or any machine that is not Debian-based.
#
# usage: try-in-docker.sh [directory-with-debs]   (default: current directory)
#
# The image defaults to debian:bookworm; override with FOPS_IMAGE, e.g.
#   FOPS_IMAGE=ubuntu:24.04 ./try-in-docker.sh
# On Apple Silicon the arm64 package runs natively.
set -euo pipefail

dir="$(cd "${1:-.}" && pwd)"
image="${FOPS_IMAGE:-debian:bookworm}"

command -v docker >/dev/null || {
	echo "Docker is required: https://docs.docker.com/get-docker/" >&2
	exit 1
}

arch="$(docker version --format '{{.Server.Arch}}')"
case "$arch" in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*)
	echo "unsupported Docker architecture: $arch" >&2
	exit 1
	;;
esac

shopt -s nullglob
debs=("$dir"/fops_*_"$arch".deb)
if [ ${#debs[@]} -eq 0 ]; then
	echo "no fops_*_$arch.deb found in $dir" >&2
	exit 1
fi
deb="$(basename "${debs[0]}")"

echo "Starting $image ($arch) with $deb installed. Type 'exit' to leave; the container is discarded."
exec docker run --rm -it --platform "linux/$arch" -v "$dir":/debs:ro "$image" bash -c "
	apt-get install -y -qq /debs/$deb >/dev/null &&
	echo &&
	fops --version &&
	echo 'Try: fops --help   (Docker images strip man pages; man fops works on a normal install)' &&
	cd /tmp && exec bash"
