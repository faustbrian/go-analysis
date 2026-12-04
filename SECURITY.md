# Security policy

## Supported code

go-analysis is deprecated in favor of
[Glippy](https://github.com/faustbrian/glippy) v1.1.0 and later and will be
archived. It receives no further fixes, including security fixes, in any
release or on `main`. Move to Glippy, which runs every go-analysis rule
unchanged under the same rule ID; [DEPRECATION.md](DEPRECATION.md) describes
the migration.

## Report a vulnerability

Reports are still read so that a confirmed issue can be checked against
Glippy, but go-analysis itself will not be patched.

Do not include exploit details, repository secrets, private source, or target
diagnostic output in a public issue. Use the repository's private security
reporting facility when available. If private reporting is unavailable, ask a
maintainer for a private contact channel without disclosing the vulnerability.

Include the affected version, rule or command, minimal secret-free
reproduction, impact, and any known mitigation. Reports about analyzer escape,
target-code execution, path disclosure, configuration parsing, report leakage,
artifact integrity, or dependency compromise are in scope.

## Security boundaries

The maintained [security and threat model](docs/security.md) documents trust
boundaries, abuse cases, controls, residual risks, report handling, and release
verification.

`analysis` parses configuration and Go source but does not execute target
code or configuration programs. It does not load untrusted analyzer plugins.
Reports use repository-relative paths and omit source snippets. Configuration,
diagnostics, suppressions, and SARIF artifacts may still reveal package names
or policy decisions and should receive the repository's normal access controls.

The suite complements gosec, govulncheck, CodeQL, dependency review, race
testing, and fuzzing. It is not a sandbox, compiler, malware scanner, or proof
of memory safety.

The supported local reproducibility check is
`./scripts/reproducible-build.sh`; candidate archive verification uses
`./scripts/verify-release.sh <version>`. The current repository workflow does
not publish archives. If a release has attached archives, consumers should
verify their published checksums before execution.
