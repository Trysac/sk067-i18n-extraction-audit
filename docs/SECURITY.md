# Security notes

## Threat model

`github.com/Trysac/sk067-i18n-extraction-audit` is a pure library without I/O. The CLI wrapper reads the files passed to it as text. The audit is intended for the user's own code.

Defended:

- **Execution of analysed code**: the audit never runs the analysed code, and reads files as text only.
- **Network and environment**: the tool makes no network calls and reads no environment variables.
- **Non-deterministic output**: output order is stable and byte-identical across runs on the same input.
- **Untrusted input**: invalid input returns explicit errors instead of panicking.

Not defended or limited:

- **Heuristics**: detection is pattern-based text analysis. It can report false positives and miss strings built in unusual ways. Lines marked with `i18n-ignore` are skipped.
- **Trust in the input**: a crafted file can still produce misleading findings; the report does not validate the meaning of translations.
- **Translation values**: values are never copied into the report, but file paths and line numbers are.
- **Supply chain**: the library uses the Go standard library only. Verify `go.sum` and run `govulncheck` as part of the local gates.
- **Insecure samples**: any vulnerable or insecure sample in fixtures or examples is inert data and is never executed.

## Publishing

Releases are git tags served through the Go module proxy and checksum database. No registry token is stored in the repository.

To report a vulnerability, see [SECURITY.md](../SECURITY.md).
