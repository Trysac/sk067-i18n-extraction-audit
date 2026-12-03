# Usage

## Commands

```text
i18n-audit scan <path> [--format json|md]
i18n-audit catalog <dir> --base <lang> [--src <path>] [--format json|md]
```

- `scan` applies rules R01-R05 to the source files below `<path>` (or to one file).
- `catalog` compares the `*.json` files in `<dir>` (one per language, file stem = language)
  against the base language and applies R06 and R07. With `--src` it also applies R08.

## Flags

| Flag | Meaning |
|---|---|
| `--format json\|md` | output format, default `json` |
| `--base <lang>` | base language file stem, required by `catalog` |
| `--src <path>` | code folder used to find orphan keys (R08) |
| `-h`, `--help` | print usage, exit 0 |

`--flag value` and `--flag=value` are both accepted.

## Exit codes

- `0` no findings
- `1` findings
- `2` usage error or unreadable input (missing path, invalid JSON, size limit)

## Output

Findings are ordered by file, line, rule and key, so two runs on the same input give
byte-identical output. The catalog command adds a coverage matrix per language
(translated, total, missing, integer percent). Messages name keys and placeholder
names only; translation values are never copied.

## Limits

Source files up to 1 MiB, catalogs up to 5 MiB, 5000 source files, lines up to 4000
bytes, 100000 keys per catalog, JSON nesting up to 20 levels. Larger input exits with 2.

## Skipped input

Test files (`*.test.*`, `*.spec.*`, `*_test.*`, `*Test.*`), the folders `node_modules`,
`.git`, `vendor`, `dist`, `build`, `test`, `tests`, `__tests__`, `__mocks__`, `testdata`
and `fixtures`, comment lines, and lines containing `i18n-ignore`.
