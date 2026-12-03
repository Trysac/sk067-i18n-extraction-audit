# Stack

## Used

| Tool | Why |
|---|---|
| Go >= 1.23 | Oldest supported release line; one toolchain covers build, test and format. |
| Go modules | Built-in dependency management with checksum verification (`go.sum`). The library has no third-party dependencies. |
| gofmt + go vet | The canonical formatter and static checks; no configuration to maintain. |
| go test (race detector, cover) | Built-in tests, runnable examples, race detection and coverage. |
| govulncheck | Official scanner that reports only vulnerabilities reachable from the code. |
| gitleaks | Secret scanning in the local gates. |
| POSIX sh and awk | Used only by the Lite skill scripts in `skill/`, which run without the CLI. |

## Discarded

| Tool | Why not |
|---|---|
| golangci-lint | Large external tool; `go vet` is enough for a small library. |
| testify | The standard `testing` package keeps the module dependency-free. |
| Makefile / shell scripts for gates | Not portable to Windows; the gates are a stdlib Go program. |
| GitHub Actions | Not used; the repository is validated locally. |
