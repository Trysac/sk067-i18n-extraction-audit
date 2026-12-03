# Architecture

## Purpose

`github.com/Trysac/sk067-i18n-extraction-audit` is a small, dependency-free Go library and CLI that audits i18n readiness: hardcoded UI strings, concatenated messages, manual plurals, fixed date and currency formats, and missing, mismatched or orphan translation keys. Run it before sending strings to translators.

## Shape

```text
caller code --> package i18nextractionaudit (repository root)
                    |
                    +-- pure functions, no I/O, no global mutable state
                    +-- cmd/i18n-audit (thin wrapper: reads files, prints report, sets exit code)
```

- **Public API**: the exported identifiers of the root package. Unexported identifiers may change without a major version.
- **Scan rules**: R01-R05 are applied to source files by `scan`.
- **Catalog rules**: R06-R07 compare JSON translation catalogs per language; R08 compares catalog keys with keys used in source when `--src` is given.
- **Errors**: invalid input returns an error. The library does not panic, print or exit.
- **Side effects**: none in the library. File reading happens only in the `cmd/i18n-audit` wrapper.
- **Determinism**: output order is stable, so the same input produces byte-identical output across runs.

## Quality contract

The local gates define the quality contract. See [TESTING.md](TESTING.md).

## Decisions

Architecture decisions are recorded as numbered ADRs in the repository when a feature needs I/O or a dependency.
