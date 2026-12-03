// Command harness is the single entry point of the benchmark tooling.
//
//	harness check-grammar -lang go [-root .]
//	harness generate -lang go [-root .]
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yagihash/rivus-bench/harness/coverage"
	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	if len(args) == 0 || (args[0] != "check-grammar" && args[0] != "generate") {
		fmt.Fprintln(stderr, "usage: harness check-grammar|generate -lang <go|dart|rust> [-root dir]")
		return 2
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *lang == "" {
		fmt.Fprintln(stderr, args[0]+": -lang is required")
		return 2
	}
	if args[0] == "generate" {
		if *lang != "go" {
			fmt.Fprintln(stderr, "generate: only -lang go is supported")
			return 2
		}
		if errs := gen.Generate(*root, *lang); len(errs) > 0 {
			for _, e := range errs {
				fmt.Fprintln(stderr, e)
			}
			fmt.Fprintf(stderr, "generate %s: %d problem(s)\n", *lang, len(errs))
			return 1
		}
		if err := coverage.Write(*root); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	rows, err := table.Load(filepath.Join(*root, "templates", *lang, "table.json"))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	kinds, err := table.LoadKinds(filepath.Join(*root, "grammar", *lang, "kinds.txt"))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if errs := table.Validate(rows, kinds); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(stderr, e)
		}
		fmt.Fprintf(stderr, "check-grammar %s: %d problem(s)\n", *lang, len(errs))
		return 1
	}
	fmt.Fprintf(stdout, "check-grammar %s: ok (%d rows, %d kinds)\n", *lang, len(rows), len(kinds))
	return 0
}
