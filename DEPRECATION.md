# Deprecation Policy

Deprecations MUST identify the replacement, reason, migration steps, and
earliest removal version. Public Go identifiers use a valid `Deprecated:` doc
paragraph and corresponding changelog entry.

At `v1` and later, a supported replacement SHOULD exist for at least one minor
release before removal. Security or correctness defects MAY require faster
removal when continued support would be unsafe; the release notes must explain
the exception.

Silent behavior changes, undocumented aliases, and indefinite deprecated code
are prohibited. Deprecations are checked during compatibility and release
review.

## Active deprecations

### The go-analysis module

go-analysis v1.5.0 deprecates the whole module: the `go.mod` module
deprecation comment, every public package, and the `golib-analysis` command.

Reason: [Glippy](https://github.com/faustbrian/glippy) v1.1.0 consolidates
these rules into one Go linter. Every rule ships there as an exact-ID policy
rule that runs the go-analysis v1.4.0 analyzer unchanged under the same rule
ID, so one formatter, linter, baseline and machine-output contract replaces
two engines.

Replacement and migration:

1. Install Glippy v1.1.0 or later.
2. Move the policy keys of `analysis.yml` (everything except `version`,
   `rules`, `exceptions` and `generated`) into the typed `[lint.policy]` table
   of `.glippy.toml`, spelling each snake_case key in kebab-case, and drop
   `version`.
3. List each enabled rule in `lint.rules`: blocking rules at `error` with a
   `[lint.policy.promotions]` record, advisory rules at `warn`.
4. Set `lint.fail-on = "error"` so advisory findings stay visible without
   failing, as `golib-analysis check` does.
5. Replace `exceptions`, `generated` exclusions and `//analysis:ignore`
   directives with Glippy suppressions, baselines and path overrides. Per-rule
   `severity` overrides, `sync-policy` and the `go vet -vettool` mode are not
   ported: set each rule's severity in `lint.rules`, and run `glippy lint`
   where the vettool ran. Glippy never analyzes test files, as configured
   `golib-analysis check` does not.

Glippy's [v1.1.0 release notes](https://github.com/faustbrian/glippy/blob/main/docs/releases/v1.1.0.md)
describe the policy rules and the migration in full.

Removal: nothing is removed. v1.5.0 changes no behavior, so existing
consumers keep working. After the known consumers migrate, the repository is
archived and receives no further fixes, including security fixes; no later
release is planned.

### `analysis.LoadConfig`

`LoadConfig` is deprecated because its signature cannot propagate caller
cancellation or deadlines through configuration-file I/O. Replace calls with:

```go
config, err := analysis.LoadConfigContext(ctx, path, knownRules)
```

Callers must pass the context that owns the surrounding command or operation.
`LoadConfig` retains its existing context-free behavior during migration.

Support for `LoadConfig` is frozen for the longer of 180 days after the first
stable release containing this deprecation and two subsequently published
stable minor releases. Removal is permitted only in an explicitly authorized
next major release after known consumers have migrated. No removal version is
currently scheduled.
