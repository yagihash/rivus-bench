package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/programs"
)

// runGenPrograms is `harness gen-programs -lang L [-root dir]`: it writes programs/<lang> from templates/<lang>/programs
// (docs/G15-PLAN.md §1.3). With no program template it writes nothing.
func runGenPrograms(args []string, stderr *os.File) int {
	fs := flag.NewFlagSet("gen-programs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *lang != "go" && *lang != "dart" && *lang != "rust" {
		fmt.Fprintln(stderr, "gen-programs: -lang go, dart or rust is required")
		return 2
	}
	files, errs, err := programs.Generate(*root, *lang)
	if err == nil && len(errs) > 0 {
		err = fmt.Errorf("%d problem(s):\n%s", len(errs), joinLines(errs))
	}
	if err == nil {
		err = programs.Write(*root, *lang, files)
	}
	if err != nil {
		fmt.Fprintln(stderr, "gen-programs:", err)
		return 1
	}
	return 0
}

// runCheckPrograms is check-grammar -lang L -set programs: the checks of the templates and of reach.json, and that the committed tree
// equals a fresh generation.
func runCheckPrograms(lang, root string, stdout, stderr *os.File) int {
	if errs := programs.CheckTree(root, lang); len(errs) > 0 {
		fmt.Fprintln(stderr, joinLines(errs))
		fmt.Fprintf(stderr, "check-grammar %s -set programs: %d problem(s)\n", lang, len(errs))
		return 1
	}
	fmt.Fprintf(stdout, "check-grammar %s -set programs: ok\n", lang)
	return 0
}

func joinLines(ss []string) string {
	s := ""
	for i, l := range ss {
		if i > 0 {
			s += "\n"
		}
		s += l
	}
	return s
}
