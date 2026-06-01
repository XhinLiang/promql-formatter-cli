// Package promqlfmt formats PromQL queries.
//
// Two backends are available:
//   - "vic":  VictoriaMetrics metricsql.Prettify (the default)
//   - "main": a custom Prometheus-AST formatter with Grafana $variable support
package promqlfmt

// Backend names accepted by Format.
const (
	BackendVic  = "vic"
	BackendMain = "main"
)

// Format formats promql using the named backend.
// An empty or unrecognized backend falls back to BackendVic.
func Format(promql, backend string) (string, error) {
	switch backend {
	case BackendMain:
		return FormatMain(promql)
	default: // BackendVic and anything else
		return FormatVic(promql)
	}
}
