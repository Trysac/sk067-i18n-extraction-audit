# Project record

## Objective

Give web and mobile teams a concrete, deterministic list of i18n problems before they send strings to translators: hardcoded UI text (R01), concatenated translatable messages (R02), manual plurals (R03), fixed date formats (R04), fixed currency or number separators (R05), keys missing from a language (R06), placeholders that differ between languages (R07) and orphan keys (R08).

## Scope

- In scope: the public API documented in [README.md](../README.md), the `i18n-audit` CLI with `scan` and `catalog`, and the Lite agent skill in `skill/`.
- Out of scope: translating text, calling translation services, visual right-to-left checks and running pseudolocalization tests. Anything that needs dependencies or I/O beyond the CLI wrapper requires an accepted ADR.

## Timeline

| Date | Event |
|---|---|
| 2026 | Repository created from the factory utility template. |

## Effort metrics

Measured values only; a value that has not been measured stays "pending measurement".

| Metric | Value |
|---|---|
| Tokens (input / output) | 433634 / 224308 |
| Hours (human) | pending measurement |
| Cost (USD) | 1.4098 |

## Factory run sk067 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4867 | 128000 | 0 | 5250 | 0.6451 |
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4867 | 79025 | 0 | 5250 | 0.4003 |
| 2026-12-03 | fix-1 | claude-sonnet-5-5 | no | 8 | 1615 | 9518 | 63434 | 0.0463 |
| 2026-12-03 | fix-2 | claude-sonnet-5-5 | no | 6 | 686 | 9175 | 46169 | 0.0344 |
| 2026-12-03 | audit | claude-sonnet-5-5 | no | 16 | 7828 | 47874 | 226639 | 0.2207 |
| 2026-12-03 | fix-3 | claude-sonnet-5-5 | no | 8 | 2229 | 12222 | 67603 | 0.0596 |
| 2026-12-03 | docs | claude-haiku-5-5 | no | 9517 | 4925 | 0 | 0 | 0.0034 |

Total: $1.4098. Prices: Anthropic list prices. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).
