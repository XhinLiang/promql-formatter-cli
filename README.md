# promql-formatter-cli

A Go library and CLI for formatting (prettifying) PromQL queries.

It powers the [promql-formatter](https://github.com/XhinLiang/promql-formatter)
Chrome extension and can also be used standalone.

Two backends are available:

- **`vic`** (default) — [VictoriaMetrics `metricsql.Prettify`](https://github.com/VictoriaMetrics/metricsql).
- **`main`** — a custom Prometheus-AST formatter with Grafana `$variable` support.

## Install

```sh
go install github.com/xhinliang/promql-formatter-cli/cmd/promql-formatter@latest
```

## CLI usage

```sh
# format an argument (default backend: vic)
promql-formatter 'sum(rate(http_requests_total[1m])) by (job)'

# read from stdin, choose a backend
echo 'sum(rate(http_requests_total[1m])) by (job)' | promql-formatter --formatter main
```

Flags:

- `--formatter vic|main` — choose the backend (default `vic`).
- `--version` — print the version.

## Library usage

```go
import promqlfmt "github.com/xhinliang/promql-formatter-cli"

out, err := promqlfmt.Format(query, "vic") // or promqlfmt.FormatVic / promqlfmt.FormatMain
```

## License

Apache-2.0. See [LICENSE](LICENSE).

## Acknowledgements

The `main` backend originates from the [o11y.tools](https://o11y.tools/) PromQL
prettifier (Apache-2.0). The `vic` backend wraps VictoriaMetrics `metricsql`.
