<p align="center">
  <img src="assets/logo.svg" width="120" alt="promql-formatter logo">
</p>

<h1 align="center">promql-formatter-cli</h1>

<p align="center">
  <b>Format PromQL from your terminal.</b><br>
  A small Go <b>library + CLI</b> that prettifies PromQL queries.
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/xhinliang/promql-formatter-cli"><img src="https://pkg.go.dev/badge/github.com/xhinliang/promql-formatter-cli.svg" alt="Go Reference"></a>
  <a href="https://goreportcard.com/report/github.com/xhinliang/promql-formatter-cli"><img src="https://goreportcard.com/badge/github.com/xhinliang/promql-formatter-cli" alt="Go Report Card"></a>
  <a href="https://github.com/XhinLiang/promql-formatter-cli/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/XhinLiang/promql-formatter-cli/ci.yml?branch=main&label=CI&logo=github" alt="CI"></a>
  <a href="https://github.com/XhinLiang/promql-formatter-cli/releases"><img src="https://img.shields.io/github/v/release/XhinLiang/promql-formatter-cli?sort=semver" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/XhinLiang/promql-formatter-cli?color=blue" alt="License"></a>
</p>

---

## ✨ Features

- 🧹 **Prettify any PromQL / MetricsQL query** into a readable, multi-line form.
- 🔀 **Two backends** — `vic` (VictoriaMetrics `metricsql.Prettify`, the default) and `main` (a custom Prometheus-AST formatter with Grafana `$variable` support).
- 📦 **Library _and_ CLI** — drop it into your Go code, or run it from the shell.
- 🪶 **Zero config, no network** — pure Go, formats locally.
- 🧩 Powers the [promql-formatter](https://github.com/XhinLiang/promql-formatter) Chrome extension via WebAssembly.

## 🎬 Example

```console
$ promql-formatter 'sum(rate(http_requests_total[1m]))by(job) / sum(rate(http_requests_total[1m] offset 1d))by(job) > 1.5'
```

```promql
(
  sum(rate(http_requests_total[1m])) by(job)
    /
  sum(rate(http_requests_total[1m] offset 1d)) by(job)
)
  >
1.5
```

## 📦 Install

```sh
go install github.com/xhinliang/promql-formatter-cli/cmd/promql-formatter@latest
```

Or grab a source build:

```sh
git clone https://github.com/XhinLiang/promql-formatter-cli.git
cd promql-formatter-cli
go build -o promql-formatter ./cmd/promql-formatter
```

## 🚀 Usage

### CLI

```sh
# format an argument (default backend: vic)
promql-formatter 'sum(rate(http_requests_total[1m])) by (job)'

# read from stdin, pick a backend
echo 'sum(rate(http_requests_total[1m])) by (job)' | promql-formatter --formatter main
```

| Flag | Description | Default |
|------|-------------|---------|
| `--formatter` | Backend: `vic` or `main` | `vic` |
| `--version` | Print version and exit | |

### Library

```go
import promqlfmt "github.com/xhinliang/promql-formatter-cli"

func main() {
    out, err := promqlfmt.Format("sum(rate(x[1m]))by(a)", "vic")
    // or: promqlfmt.FormatVic(...) / promqlfmt.FormatMain(...)
    _ = err
    println(out)
}
```

## 🔧 Backends

| Backend | Engine | Notes |
|---------|--------|-------|
| **`vic`** _(default)_ | [VictoriaMetrics `metricsql.Prettify`](https://github.com/VictoriaMetrics/metricsql) | Robust, MetricsQL-aware prettifier. |
| **`main`** | [Prometheus](https://github.com/prometheus/prometheus) parser + custom AST visitor | Adds Grafana `$variable` / `$__interval` handling and `offset` fix-ups. |

## 🤝 Contributing

Issues and PRs are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md). Run `go test ./...` and `go vet ./...` before opening a PR.

## 📄 License

[Apache-2.0](LICENSE).

## 🙏 Acknowledgements

The `main` backend originates from the [o11y.tools](https://o11y.tools/) PromQL prettifier (Apache-2.0). The `vic` backend wraps VictoriaMetrics [`metricsql`](https://github.com/VictoriaMetrics/metricsql).
