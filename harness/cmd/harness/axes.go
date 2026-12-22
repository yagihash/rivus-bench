package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/toolver"
	"github.com/yagihash/rivus-bench/harness/truth"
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

// runAxes is take-truth and check-grammar with -set axes (G24): the truth of axes/<lang>/fixtures, and the check of the tables, the
// fixtures and the committed truth. With no tree, take-truth does nothing.
func runAxes(cmd, lang, root, only string, twice bool, stdout, stderr *os.File) int {
	if lang != "go" && lang != "dart" && lang != "rust" {
		fmt.Fprintln(stderr, cmd+": -set axes: -lang go, dart or rust is required")
		return 2
	}
	if cmd == "check-grammar" {
		errs := axes.CheckTruth(root, lang)
		if lang == "dart" {
			tables, err := axes.Load(axes.TablesDir(root, lang))
			if err != nil {
				errs = append(errs, err.Error())
			}
			errs = append(errs, checkAxesProbeShadow(tables)...)
		}
		if len(errs) > 0 {
			fmt.Fprintf(stderr, "%s\ncheck-grammar %s -set axes: %d problem(s)\n", joinLines(errs), lang, len(errs))
			return 1
		}
		fmt.Fprintf(stdout, "check-grammar %s -set axes: ok\n", lang)
		return 0
	}
	if _, err := os.Stat(axes.Dir(root, lang)); os.IsNotExist(err) {
		return 0
	}
	toolver.Warn(stderr, lang, axes.MetaPath(root, lang))
	globs := truth.SplitOnly(only)
	files, err := axes.Take(root, lang, globs)
	if err == nil && twice {
		var again map[string][]byte
		if again, err = axes.Take(root, lang, globs); err == nil {
			err = truth.Same(files, again)
		}
	}
	if err == nil {
		err = axes.WriteTruth(root, lang, files)
	}
	if err == nil {
		var meta []byte
		if meta, err = axes.Meta(root, lang); err == nil {
			err = writeSetMeta(stderr, lang, axes.MetaPath(root, lang), len(globs) == 0, meta)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "take-truth "+lang+" -set axes:", err)
		return 1
	}
	return 0
}
