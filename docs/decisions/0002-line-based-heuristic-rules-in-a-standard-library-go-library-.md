# Line-based heuristic rules in a standard-library Go library with a thin CLI

Status: accepted (generated, pending human review)

## Context

The factory needs a deterministic i18n audit that never executes analysed code, uses no network or environment, and ships both as a CLI and as an agent skill that must work without building anything.

## Decision

Implement rules R01-R05 as precompiled regular expressions applied per line, and R06-R08 as comparisons of flattened JSON catalogs, in the root package. The whole CLI is the Run function, so tests cover it, and cmd/i18n-audit is a one-line wrapper. Placeholders are extracted by a small brace scanner that skips ICU branches. The Lite skill duplicates R01-R05 in awk so it stays self-sufficient.

## Consequences

No dependencies and fully reproducible output. Detection is heuristic: multi-line markup and run-time built keys can be missed, and some strings can be false positives. This is documented in docs/rules.md, and the i18n-ignore marker covers false positives. The awk and Go rule sets must be kept in sync by hand.
