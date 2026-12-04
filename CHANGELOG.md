# Changelog

All notable changes to this project are documented here. The project follows
semantic versioning; compatibility decisions are described in
[the compatibility policy](docs/compatibility.md).

## 1.5.0 - 2026-12-04

### Deprecated

- Deprecate the module, every public package, and `golib-analysis` in favor
  of the policy rules in [Glippy](https://github.com/faustbrian/glippy)
  v1.1.0 and later, which run the same analyzers unchanged under the same
  rule IDs. go-analysis will be archived and receives no further fixes,
  including security fixes.

This release changes no behavior and removes nothing. Migration: see
[DEPRECATION.md](DEPRECATION.md).

## 1.4.0 - 2026-12-03

### Added

- Add the advisory `domain/typed-identifier` rule and the
  `typed_identifier_packages` and `typed_identifier_allowed_packages` policy
  fields. In governed domain packages it reports exported struct fields,
  function and method parameters and named results whose names end in `ID`,
  `Id`, `UUID` or `Key` and whose type is a bare `string`, `int`, `int64`,
  `uint64`, `[]byte` or `uuid.UUID`, or one pointer to one, unless a reasoned
  `//analysis:untyped-identifier` marker stands on its own line above the
  declaration.
- Add the `domain` rule category.

Migration: with `golib-analysis check`, the new rule is advisory and does not
change the exit status. The raw multichecker and `go vet -vettool` mode run
the rule with no domain packages configured, so it reports nothing there.
See the [rule catalog](docs/rules.md) for migration guidance.

## 1.3.0 - 2026-12-02

### Added

- Add the advisory `money/no-float-amount` rule. It reports float-typed
  struct fields, parameters and named results whose names end in a monetary
  word, and float-derived values that reach go-money functions or methods.
  The rule needs no configuration.
- Add the advisory `resilience/idempotent-mutation` rule and the
  `idempotent_mutation_packages` policy field. In governed packages it reports
  go-jsonrpc registrations, and `POST`, `PUT`, `PATCH` or `DELETE` routes
  registered through `net/http` or go-router, whose handler does not reach a
  go-idempotency routing entry point, unless a reasoned
  `//analysis:idempotent` marker stands on its own line above the
  registration.
- Add the advisory `messaging/outbox-only` rule and the
  `outbox_relay_packages` policy field. It reports direct publish calls to
  go-kafka (including its kafkaservice and adapters/service producers),
  go-rabbitmq-queues, go-rabbitmq-streams, franz-go and AMQP clients outside
  configured outbox relay packages.
- Add the `money`, `resilience` and `messaging` rule categories.

### Changed

- Update `golang.org/x/tools` to v0.53.0 and `go.yaml.in/yaml/v3` to v3.0.6,
  with `golang.org/x/mod` v0.43.0 and `golang.org/x/sync` v0.25.0.

Migration: with `golib-analysis check`, the new rules are advisory and do not
change the exit status. The raw multichecker and `go vet -vettool` mode do not
apply advisory status: they now also run `money/no-float-amount` and
`messaging/outbox-only` with no relay packages, and their findings make
`go vet` exit non-zero like every other diagnostic in that mode. Repositories
that run the vettool directly should fix or suppress the new findings, or
configure relay packages through `golib-analysis check`, before upgrading. See
the [rule catalog](docs/rules.md) for migration guidance.

## 1.2.4 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.

## 1.2.3 - 2026-10-13

This entry records a prepared compatible patch; publication is separate. Adopt
`github.com/faustbrian/go-analysis@v1.2.3` only after its public tag and module
are available. Severity overrides now affect reporting; status overrides remain
independent and still determine whether the command exits for blocking findings.

### Fixed

- Propagate configured rule severity into report inventories, JSON and SARIF
  descriptors and result levels without changing registry defaults or runtime
  blocking/status policy.

### Source accountability

The prepared patch includes these twelve non-merge source commits after public
v1.2.2 (`acd2af4729d885493b9d26c9295525bd738decd8`) through
`70b8c0c5f7d663be361833ddb5ea6588a969ee7c`. The current reporting repair is outside
that frozen range. The retained Unreleased documentation entry describes the
formerly observed propagation limitation, now resolved above; prior release
notes and other pending entries remain unchanged.

- [98cd8e0f17](https://github.com/faustbrian/go-analysis/commit/98cd8e0f179ec9d5eba8bca2366ec426a1bc3fc0),
  [5a0d6a4774](https://github.com/faustbrian/go-analysis/commit/5a0d6a4774ba8437be22627a8472c58b5d5b5fc0),
  [4e1a3864cd](https://github.com/faustbrian/go-analysis/commit/4e1a3864cdac65ce4909d15e0ea05d87d12e8130).
- [4e87181bc0](https://github.com/faustbrian/go-analysis/commit/4e87181bc0225f8251ef89e790901f064444e9bc),
  [ac72f91f1d](https://github.com/faustbrian/go-analysis/commit/ac72f91f1d39c17216b3f05d32ba7a8704de6609),
  [d52797a69f](https://github.com/faustbrian/go-analysis/commit/d52797a69f7457187680f0ba1b5f3c2172b3f530).
- [d4d8de98b8](https://github.com/faustbrian/go-analysis/commit/d4d8de98b884095ab81dcb3065265b55d27bb697),
  [a39dc6661c](https://github.com/faustbrian/go-analysis/commit/a39dc6661c6c7e7211935a3758e6145a6eebe137),
  [a818edc194](https://github.com/faustbrian/go-analysis/commit/a818edc194bd5938fc6c4a2e6bbe2246a431d3e7).
- [c0514f2dce](https://github.com/faustbrian/go-analysis/commit/c0514f2dce35f1a8385cc24f55cfa4fa5f600171),
  [ae7ea62850](https://github.com/faustbrian/go-analysis/commit/ae7ea628509c4758e64201f061a21e5084209a63),
  [70b8c0c5f7](https://github.com/faustbrian/go-analysis/commit/70b8c0c5f7d663be361833ddb5ea6588a969ee7c).

## Unreleased

### Documentation

- Clarify analyzer proof scope, borrowed registry metadata, cooperative
  cancellation, report disclosure and suppression association. Document the
  existing driver severity-override propagation limitation and refresh the
  native public documentation snapshot without changing runtime behavior.

## 1.2.2 - 2026-10-07

### Changed

- Update the Go analysis and package-loading dependency to
  `golang.org/x/tools` v0.51.0.

## 1.2.1 - 2026-10-02

### Changed

- Refresh `golang.org/x/tools` to v0.50.0 and its dependencies:
  `golang.org/x/mod` v0.41.0 and `golang.org/x/sync` v0.23.0. This
  includes upstream SSA and Go vettool dependency-export updates.
- Include upstream checksum-database security fixes from
  `golang.org/x/mod`; these paths are not used by the analyzer runtime.

## 1.2.0 - 2026-09-30

### Added

- Add `ParseConfigBytes` to validate an in-memory policy snapshot against the
  same strict public configuration contract as file loading.

### Fixed

- Validate the exact bounded canonical policy snapshot copied by `sync-policy`
  and reject oversized local policy comparisons.

### Documentation

- Correct release guidance to distinguish local archive verification from the
  current source-only publication workflow.

## 1.1.1 - 2026-09-13

### Changed

- Raise the minimum Go toolchain from 1.26.6 to 1.27.0.
- Refresh `go.yaml.in/yaml/v3` to v3.0.5, `golang.org/x/tools` to v0.49.0,
  and indirect `golang.org/x/mod` to v0.39.0.
- Register the released public API baseline with the shared compatibility gate.
- Retain the analyzer rule-inventory compatibility check in the conformance
  gate alongside the maintained API baseline.

## 1.1.0 - 2026-09-09

### Added

- Add context-aware configuration loading and propagate caller cancellation
  through configured command and driver paths.

### Deprecated

- Deprecate context-free `LoadConfig`; it retains its v1 behavior while callers
  migrate to cancellable `LoadConfigContext` under the frozen support interval
  in `DEPRECATION.md`.

### Changed

- Adopt the checksum-verified `go-library-tools` v1.4.0 CLI, declare complete
  schema-v2 cohesion metadata for the public analyzer suite, and expose the
  repository-local `make cohesion` validation target.

- Pin the final W14 `go-library-tools` v1.4.0 reusable workflow so CI enforces
  specification decisions, conformance bindings, source monitoring, and change
  control while retaining package-owned policy, compatibility snapshots,
  corpus fixtures, and mutation evidence.

### Documentation

- Add an executable public-package quick start, package-selection guidance,
  canonical installation commands, the exact minimum Go version, and explicit
  support and security links.

- Link the public module to the immutable v1.4.0 Golib ecosystem index and
  Tooling family guidance, and publish package-selection metadata.

- Register the root module as an OASIS SARIF 2.1.0 output producer with pinned
  specification, Errata 01, official-schema, and maintained-peer sources. The
  [specification decision register](docs/specification-decisions.md) now
  governs document identity, descriptors, severity, locations, and policy
  inventory extensions. CI uses the immutable shared specification checker and
  runs the focused SARIF conformance lane.

  - ANALYSIS-SARIF-DEC-001 sha256:17265c8ab7034c11c708246b57b5fbd3ae15036d0e59817e56cae4067efc8918
  - ANALYSIS-SARIF-DEC-002 sha256:fa61314a23e203d86c1136f7aa5a1071fcebb2ab0b2ab63c8f11902f68d42ffe
  - ANALYSIS-SARIF-DEC-003 sha256:ab6c926c60099de383141d45d915141b03e2311ecc76f8fe6d11faea14ea5842
  - ANALYSIS-SARIF-DEC-004 sha256:ad94b169d618fe9b8aadd239070930af6f0f27be14e0f24ea92912d9256d3c25
  - ANALYSIS-SARIF-DEC-005 sha256:15ead81793386cb7e6b123302e7b0a83e1c703f36834bbc12cf81f3479d63e82

- Replace release-process evidence and archived monorepo links with a
  package-owned documentation index.

## 1.0.0 - 2026-08-25

### Changed

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Documentation

- Link the package README to package-owned documentation.

### Distribution

- Include the canonical MIT licence in the independently published module.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-analysis` identity while preserving its documented API and behavior.
- Use a deterministic execution budget for default fuzz smoke campaigns while
  allowing explicit duration overrides for extended fuzzing.
- Made command exit-code and vettool fallback orchestration independently
  testable while preserving the standalone CLI behavior.
- Treat stderr write failures as terminal command errors without falling
  through to analyzer execution or invoking the exit callback twice.

### Added

- Deterministic analyzer platform with strict versioned configuration,
  suppressions, reviewed policy exceptions, JSON, SARIF, standalone, and
  vettool execution.
- Governed architecture, context, HTTP, lifecycle, observability, API, safety,
  and security rule families.
- Exact production statement coverage, mutation, fuzz, race, benchmark,
  documentation, compatibility, vulnerability, and reproducible-build gates.
- Deterministic six-platform release archives, checksums, embedded versions,
  local verification, and a tag-only least-privilege publication workflow.
- Rule governance, rollout, command/API reference, contributor, security,
  compatibility, custom-rule, and FAQ documentation.
- Typed detection of `context.WithoutCancel` below approved composition roots,
  closing the deliberate-detachment gap left by `go vet` `lostcancel`.
- Mutation enforcement for shared configuration, driver, governance, and every
  shipped analyzer package, including boundary fixtures that distinguish
  package-selection, process-control, and variadic-sink decisions.
- Exact generated-file exclusion paths, preventing untrusted generated headers
  and hidden suppression directives from bypassing analysis outside reviewed
  generator outputs.
- Configured exported interface role naming with typed alias and constraint
  handling, exact compatibility names, and non-overlapping package trees.
- Deterministic validation of configured layer and bounded-context dependency
  cycles that are invisible to Go's package import-cycle check.
- Detection of goroutines proven to start from immediately executed
  package-global initializers while accepting stored and indirect callbacks.
- Test-boundary recognition for process-control policy, preventing panic,
  `log.Fatal`, and `os.Exit` fixtures from becoming production diagnostics.
- Maintained security threat model covering target execution, configuration,
  paths, reports, suppressions, resource exhaustion, and supply chain.
- Independent allocation and race gates so race instrumentation cannot create
  platform-sensitive allocation-budget failures.
- Explicit allocation ceilings for every shipped analyzer plus a tightened
  five-second and 256-MiB checked-in corpus budget.
- A complete owned-repository corpus gate that rejects mixed-revision evidence
  and preserves private deterministic reports with exact revision fingerprints.
- Candidate-specific cold, warm, and peak-memory budgets for both complete
  owned-corpus passes, retained with the private release evidence.
- JSON and SARIF writer benchmarks over 1,000-diagnostic reports plus an
  executable zero-fact-surface contract for every shipped analyzer.
- Immutable committed-HEAD corpus snapshots for release evidence while sibling
  worktrees continue changing.
- Stable JSON and SARIF empty-array encoding for diagnostic, exception,
  suppression, rule, and result inventories.
- Precise acceptance of `http.DefaultTransport` only when it is immediately
  asserted to `*http.Transport` and cloned into caller-owned state.
- Fuzz coverage for JSON and SARIF encoding, path rejection, injection safety,
  empty inventories, and source-bearing field exclusion.
- Required semantic-versioned evidence for every consuming-policy promotion
  from advisory to blocking, preventing silent CI escalation.
- A release evidence index covering every rule's precision, ownership,
  promotion, corpus, suppression, performance, and security posture.
- A source-reviewed false-positive sample report for every rule emitted by the
  complete owned-corpus discovery baseline.
- A complete per-analyzer semantic near-miss manifest enforcing alias,
  embedding, generic, interface, and closure fixtures for every shipped rule.
- Registry rejection of duplicated external authority records that could encode
  contradictory ownership or compatible-configuration prescriptions.
- Suppression parsing now rejects duplicated metadata keys instead of retaining
  an ambiguous last value in the audit inventory.
- A canonical `.go-version` contract now fails local or workflow toolchain
  drift instead of relying on independently maintained version strings.
- Concurrency-safe diagnostic emission budgets that stop checker accumulation
  at 100,000 findings before the reporting layer revalidates the same bound.
- Allocation budgets isolated from coverage instrumentation while remaining
  enforced by the ordinary test phase before exact coverage runs.
- Explicit lock must-analysis ceilings of 4,096 CFG blocks and 256 lock
  identities, with deterministic analyzer failure beyond either boundary.
- Offline `sync-policy` check and update commands plus reproducible Make targets
  for canonical organization-policy synchronization and drift enforcement.
- Advisory typed detection of attacker-controlled values reaching configured
  metric label-name positions, distinct from high-cardinality label values.
- Aggregate allocation ceiling adjusted from 160 to 180 for independently
  governed analyzers; the current aggregate uses 177 allocations.
- Configurable typed transaction rollback ownership that requires an immediate
  deferred rollback after the exact terminating constructor error guard.
- A least-privilege, commit-SHA-pinned CodeQL job now keeps the independent
  security query suite enabled for pull requests and the main branch, using a
  reviewed manual Go build supported by CodeQL without executing target code.
- Canonical corpus fixtures are now protected from user-level global ignore
  rules and verified as tracked before the corpus runner tests execute.
- A blocking Windows analyzer leg now complements Linux and macOS CI, with
  workflow-policy enforcement preventing silent loss of platform coverage.
- The strict golangci-lint suite now enables mature module, interface, metric,
  and SQL ownership authorities instead of duplicating their semantics.
- Corpus and performance runners can resolve policies from a canonical policy
  checkout while analyzing a separate absolute repository root.
- Owned corpus runs can opt into bounded, isolated local module replacements
  without editing target dependency manifests.
