# Testing

## Running

```sh
go test -cover .          # unit and end-to-end tests with coverage summary
go run ./scripts/check    # every local gate
```

## Policy

- Statement coverage of the library must stay at or above 80 %; the gate fails below it.
- Tests live in package `i18nextractionaudit_test` and exercise the public API only. They assert return values, returned errors (`errors.Is`) and their messages.
- Every rule has at least one positive and one negative case.
- Fixtures are built inline in temporary directories by the tests; no fixture files are stored in the repository.
- Tests are deterministic: no network, no wall clock, no dependence on test order, and output must be byte-identical across repeated runs.
- Each bug fix starts with a failing test that reproduces it.

## Layout

`<file>_test.go` sits next to the file it tests. Runnable `Example` functions document the public API and are verified by `go test` through their `// Output:` comments.
