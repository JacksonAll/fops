# Changelog

All notable changes to this project are documented here. The format is
based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the
project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Shorter, clearer install instructions in the README and the reviewer guide.

## [1.0.0] - 2026-12-07

First release.

### Added

- `fops create <path> [--text TEXT]`: create an empty file or one with text.
- `fops copy <src> <dst>`: copy a file, preserving its permission bits.
- `fops combine <a> <b> <out>`: write `a` followed by `b` to `out`.
- `fops delete <path>`: delete a file (never a directory; symlinks, not their targets).
- Atomic writes: temp file in the destination directory, fsync, then
  rename or link into place, so a failure never leaves a partial file.
- No overwriting without `--force`, race-free via `link(2)`.
- Documented exit codes: 0 success, 1 error, 2 usage, 3 already exists,
  4 not found, 5 permission denied.
- Debian packages for amd64 and arm64 with a man page and bash, zsh, and
  fish completions.
- Signed checksums (Sigstore), SBOMs, and build provenance for every release.

[Unreleased]: https://github.com/JacksonAll/fops/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/JacksonAll/fops/releases/tag/v1.0.0
