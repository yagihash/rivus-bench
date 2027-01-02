package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/library"
	"github.com/yagihash/rivus-bench/harness/toolver"
	"github.com/yagihash/rivus-bench/harness/truth"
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

// runLibrary is take-truth and check-grammar with -set library: the truth of library/<lang>/fixtures, and the check of the tables, the
// trees and the committed truth. With no tree, take-truth does nothing.
func runLibrary(cmd, lang, root, only string, twice bool, stdout, stderr *os.File) int {
	if lang != "go" {
		fmt.Fprintln(stderr, cmd+": -set library: -lang go is required")
		return 2
	}
	if cmd == "check-grammar" {
		if errs := library.CheckTruth(root, lang); len(errs) > 0 {
			fmt.Fprintf(stderr, "%s\ncheck-grammar %s -set library: %d problem(s)\n", joinLines(errs), lang, len(errs))
			return 1
		}
		fmt.Fprintf(stdout, "check-grammar %s -set library: ok\n", lang)
		return 0
	}
	if _, err := os.Stat(library.Dir(root, lang)); os.IsNotExist(err) {
		return 0
	}
	toolver.Warn(stderr, lang, library.MetaPath(root, lang))
	globs := truth.SplitOnly(only)
	files, err := library.Take(root, lang, globs)
	if err == nil && twice {
		var again map[string][]byte
		if again, err = library.Take(root, lang, globs); err == nil {
			err = truth.Same(files, again)
		}
	}
	if err == nil {
		err = library.WriteTruth(root, lang, files)
	}
	if err == nil {
		var meta []byte
		if meta, err = library.Meta(root, lang); err == nil {
			err = writeSetMeta(stderr, lang, library.MetaPath(root, lang), len(globs) == 0, meta)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "take-truth "+lang+" -set library:", err)
		return 1
	}
	return 0
}
