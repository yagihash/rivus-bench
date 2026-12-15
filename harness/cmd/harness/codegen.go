package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/codegen"
)

// runGenCodegen is `harness gen-codegen -lang L [-root dir]`: it writes codegen/<lang>/fixtures from templates/<lang>/codegen. With no
// table it writes nothing.
func runGenCodegen(args []string, stderr *os.File) int {
	fs := flag.NewFlagSet("gen-codegen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *lang != "go" && *lang != "dart" && *lang != "rust" {
		fmt.Fprintln(stderr, "gen-codegen: -lang go, dart or rust is required")
		return 2
	}
	files, errs := codegen.Generate(*root, *lang)
	if len(errs) > 0 {
		fmt.Fprintf(stderr, "gen-codegen: %d problem(s):\n%s\n", len(errs), joinLines(errs))
		return 1
	}
	if err := codegen.Write(*root, *lang, files); err != nil {
		fmt.Fprintln(stderr, "gen-codegen:", err)
		return 1
	}
	return 0
}
