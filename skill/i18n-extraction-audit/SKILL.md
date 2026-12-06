---
name: i18n-extraction-audit
description: "Audit i18n readiness: hardcoded UI strings, concatenation, manual plurals, fixed date/currency formats, missing or mismatched translation keys. Use when preparing an app for translation or before sending strings to translators."
metadata:
  version: "1.0.0"
---

# i18n extraction audit (Lite)

Finds what must be extracted or rewritten before translation. Lite covers rules R01-R05 in
source code with a POSIX sh and awk scanner. It needs no build and no network.

## When to use

- "Prepare the app for internationalization" or "find hardcoded texts".
- Plurals or dates that look wrong in another language.
- Before paying a translator for a batch of strings.

Use it on your own code only. It reads files and never runs them.

## When NOT to use

- Translating the strings: the audit finds extraction problems; it does not translate.
- Accessibility of the UI: use eaa-wcag-conformance-report.
- Right-to-left layout and visual QA: check those in the running app; the scan is static.
- Combined accessibility and localization launches: the a11y-i18n-pack router sequences both.
- Store listing text limits: use mobile-store-release-gate.

## Agent flow

1. Detect the framework and where translations live (JSON, PO, ARB, `.strings`).
2. Run the scanner on the source files:
   `sh skill/i18n-extraction-audit/scripts/scan.sh src/*.tsx src/*.html`
3. Group the findings (`file:line: RULE message`) by component.
4. Propose a key and an ICU MessageFormat rewrite for each finding.
5. Report a prioritised extraction plan.

Exit status: 0 no findings, 1 findings, 2 usage error.

## Rules

| Rule | Finding |
|---|---|
| R01 | visible text embedded in markup or UI calls |
| R02 | concatenated translatable text |
| R03 | manual plural |
| R04 | date with fixed format or no locale |
| R05 | fixed currency symbol or number separator |

See `references/checklist.md`. Rules R06-R08 (catalog comparison across languages) are not in Lite.

## Limits

Line-based heuristics: review each finding. A line with `i18n-ignore` is skipped.
