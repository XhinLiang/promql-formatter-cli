# Contributing

Thanks for your interest in improving **promql-formatter-cli**!

## Development

```sh
git clone https://github.com/XhinLiang/promql-formatter-cli.git
cd promql-formatter-cli

go build ./...          # build library + CLI
go test ./...           # run tests
go vet ./...            # static checks
gofmt -l .              # should print nothing
```

The library must stay platform-agnostic so the Chrome extension can compile it to
WebAssembly. Please keep it building for both targets:

```sh
go build ./...
GOOS=js GOARCH=wasm go build ./
```

## Pull requests

1. Fork and create a feature branch.
2. Add or update tests — the table-driven tests in `promqlfmt_test.go` guard
   formatting output, so new behavior should come with a test case.
3. Make sure `go test ./...`, `go vet ./...` and `gofmt -l .` are clean.
4. Open the PR with a clear description of the change and motivation.

## Reporting bugs

Open an issue with the input query, the backend used (`vic` / `main`), the actual
output, and what you expected.
