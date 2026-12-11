package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/axes"
)

// runGenAxes is `harness gen-axes -lang L [-root dir]`: it writes axes/<lang>/fixtures from templates/<lang>/axes. With no table it
// writes nothing.
func runGenAxes(args []string, stderr *os.File) int {
	fs := flag.NewFlagSet("gen-axes", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *lang != "go" && *lang != "dart" && *lang != "rust" {
		fmt.Fprintln(stderr, "gen-axes: -lang go, dart or rust is required")
		return 2
	}
	files, errs := axes.Generate(*root, *lang)
	if len(errs) > 0 {
		fmt.Fprintf(stderr, "gen-axes: %d problem(s):\n%s\n", len(errs), joinLines(errs))
		return 1
	}
	if err := axes.Write(*root, *lang, files); err != nil {
		fmt.Fprintln(stderr, "gen-axes:", err)
		return 1
	}
	return 0
}
