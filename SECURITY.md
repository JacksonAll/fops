# Security

## Supported versions

Only the latest release receives fixes.

## Reporting a vulnerability

Please report vulnerabilities privately through
[GitHub private vulnerability reporting](https://github.com/JacksonAll/fops/security/advisories/new),
not in a public issue. Include the fops version (`fops --version`), the
command you ran, and what happened. You can expect an acknowledgement within
a few days.

## Security practices

- **Dependencies.** One runtime dependency (Cobra and its flag library).
  `govulncheck` runs on every pull request and checks both dependencies and
  the Go standard library; Dependabot proposes updates weekly.
- **Static analysis.** golangci-lint runs `gosec` on every pull request. Each
  suppression must name the rule and explain why (`nolintlint` enforces it).
- **CI hardening.** GitHub Actions are pinned to full commit SHAs, workflow
  tokens are read-only unless a job needs more, and `main` only accepts
  changes through pull requests that pass every check.
- **File handling.** fops never follows a symlink when deleting, refuses
  directories and device files, never overwrites without `--force` (using
  `link(2)` so a concurrently created file cannot be replaced), and creates
  temp files with `O_EXCL` and random names in the destination directory.

## Verifying releases

Each GitHub Release includes:

| File | Purpose |
|---|---|
| `SHA256SUMS` | checksums of every artifact |
| `SHA256SUMS.sigstore.json` | keyless Sigstore signature of `SHA256SUMS`, made by the release workflow |
| `*.sbom.json` | SPDX software bill of materials for each binary |
| build provenance | SLSA attestation recorded by GitHub for every artifact |

**Checksums** (no extra tools needed):

```bash
sha256sum --ignore-missing -c SHA256SUMS
```

**Signature**, with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/):
proves `SHA256SUMS` was produced by this repository's release workflow.

```bash
cosign verify-blob SHA256SUMS \
  --bundle SHA256SUMS.sigstore.json \
  --certificate-identity-regexp '^https://github.com/JacksonAll/fops/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

**Provenance**, with the [GitHub CLI](https://cli.github.com/): proves the
package was built by GitHub Actions from this repository.

```bash
gh attestation verify fops_1.0.0_amd64.deb --repo JacksonAll/fops
```
