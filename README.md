# i18n-extraction-audit

Before you send strings to translators, you need to know which texts are still hardcoded in the UI, which messages are built by concatenation, which plurals are written by hand, which date and currency formats are fixed, and which translation keys are missing, mismatched or unused. This library and its `i18n-audit` CLI report these issues deterministically.

The `i18n-audit` CLI reads files as text only. It never runs the analysed code, uses no network and reads no environment variables. An agent skill (Lite in `skill/`) covers rules R01-R05 with POSIX sh and awk, without building the CLI.

## Install

```sh
go install github.com/Trysac/sk067-i18n-extraction-audit/cmd/i18n-audit@latest
```

Requires Go 1.23 or newer. The library is the Go package `i18nextractionaudit`, imported as `github.com/Trysac/sk067-i18n-extraction-audit`.

## Usage

```sh
i18n-audit scan <path> [--format json|md]
i18n-audit catalog <dir> --base en [--src <path>] [--format json|md]
```

Example run:

```sh
printf '<button>Save</button>\n' > index.html
i18n-audit scan . --format md
```

Output:

```text
# i18n audit: scan

Findings: 1

| Rule | Severity | Location | Message |
|---|---|---|---|
| R01 | warning | index.html:1 | visible text is embedded in markup or a UI call; extract it to a translation key |
```

`scan` handles `.js .jsx .ts .tsx .vue .html .kt .swift .dart` files. `catalog` reads flat JSON files, one per language (for example `en.json`, `es.json`), from one directory and prints a coverage matrix. Translation values are never copied into the report. Rules R01-R05 apply to `scan`; R06-R07 apply to `catalog`; R08 (orphan keys) needs `--src`.

Add `i18n-ignore` to a line to skip it.

## Library API

The public API is the root package `i18nextractionaudit`. Its main entry point for source text is `ScanSource(path, content string)`, which returns findings with `Rule` and `Line` fields. Invalid input is reported through returned errors; the library does not panic, print or exit.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no findings |
| 1 | findings |
| 2 | usage or input error |

For the threat model and the limits of the audit, see [docs/SECURITY.md](docs/SECURITY.md).

License: MIT.
