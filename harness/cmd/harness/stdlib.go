package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/gen"
)

// runGenStdlib is `harness gen-stdlib -lang L [-root dir]`: it writes stdlib/<lang>/<kind>/ from templates/<lang>/stdlib/<kind>.json.
// With no table it writes nothing.
func runGenStdlib(args []string, stderr *os.File) int {
	fs := flag.NewFlagSet("gen-stdlib", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *lang != "go" && *lang != "dart" && *lang != "rust" {
		fmt.Fprintln(stderr, "gen-stdlib: -lang go, dart or rust is required")
		return 2
	}
	if errs := gen.GenerateStdlib(*root, *lang); len(errs) > 0 {
		fmt.Fprintln(stderr, joinLines(errs))
		return 1
	}
	return 0
}

// runCheckStdlib is check-grammar -lang L -set stdlib.
func runCheckStdlib(lang, root string, stdout, stderr *os.File) int {
	if errs := gen.CheckStdlibTree(root, lang); len(errs) > 0 {
		fmt.Fprintln(stderr, joinLines(errs))
		fmt.Fprintf(stderr, "check-grammar %s -set stdlib: %d problem(s)\n", lang, len(errs))
		return 1
	}
	fmt.Fprintf(stdout, "check-grammar %s -set stdlib: ok\n", lang)
	return 0
}
