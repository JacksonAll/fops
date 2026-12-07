# Changelog

All notable changes to this project are documented here. The format is
based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the
project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `fops create`, `copy`, `combine`, and `delete` commands.
- Atomic writes: temp file, fsync, then rename/link into place.
- No overwriting without `--force`; race-free via link(2).
- Documented exit codes (0 success, 1 error, 2 usage, 3 exists,
  4 not found, 5 permission denied).
- Debian packages for amd64 and arm64 with man page and shell completions.
