// Command promql-formatter formats a PromQL query taken from a positional
// argument or from stdin, using the "vic" backend by default.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	promqlfmt "github.com/xhinliang/promql-formatter-cli"
)

const version = "0.1.0"

func main() {
	backend := flag.String("formatter", "vic", "formatter backend: vic | main")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr,
			"Usage: promql-formatter [--formatter vic|main] [query]\n\n"+
				"Formats a PromQL query given as an argument or piped via stdin.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	query, err := readQuery(flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	if strings.TrimSpace(query) == "" {
		flag.Usage()
		os.Exit(2)
	}

	out, err := promqlfmt.Format(query, *backend)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println(out)
}

// readQuery returns the query joined from positional args, or the full stdin.
func readQuery(args []string) (string, error) {
	if len(args) > 0 {
		return strings.Join(args, " "), nil
	}
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
