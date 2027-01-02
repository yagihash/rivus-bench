package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/library"
)

// runGenLibrary is `harness gen-library -lang go [-root dir]`: it writes library/<lang>/{fixtures,users} from templates/<lang>/library. With
// no cell in the plan and no table it writes nothing.
func runGenLibrary(args []string, stderr *os.File) int {
	fs := flag.NewFlagSet("gen-library", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *lang != "go" {
		fmt.Fprintln(stderr, "gen-library: -lang go is required")
		return 2
	}
	files, errs := library.Generate(*root, *lang)
	if len(errs) > 0 {
		fmt.Fprintf(stderr, "gen-library: %d problem(s):\n%s\n", len(errs), joinLines(errs))
		return 1
	}
	if err := library.Write(*root, *lang, files); err != nil {
		fmt.Fprintln(stderr, "gen-library:", err)
		return 1
	}
	return 0
}
