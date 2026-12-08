package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/toolver"
	"github.com/yagihash/rivus-bench/harness/truth"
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

// runTakeStdlib is take-truth -lang L -set stdlib [-only kinds] [-twice]: the truth of stdlib/<lang>/truth (truth.TakeStdlib).
func runTakeStdlib(lang, root, only string, twice bool, stderr *os.File) int {
	fail := func(err error) int {
		fmt.Fprintln(stderr, "take-truth "+lang+" -set stdlib:", err)
		return 1
	}
	l, err := truth.StdlibLang(truth.Langs[lang])
	if err != nil {
		fmt.Fprintln(stderr, "take-truth:", err)
		return 2
	}
	toolver.Warn(stderr, lang, filepath.Join(root, "stdlib", lang, truth.StdlibMeta))
	opt := truth.TakeOptions{Only: truth.SplitOnly(only), Stats: &truth.TakeStats{}}
	if twice {
		b, err := truth.NewBuilds()
		if err != nil {
			return fail(err)
		}
		defer b.Close()
		opt.Builds = b
	}
	files, err := truth.TakeStdlib(root, l, opt)
	if err == nil && twice {
		var again map[string][]byte
		if again, err = truth.TakeStdlib(root, l, opt); err == nil {
			err = truth.Same(files, again)
		}
	}
	if err == nil {
		err = truth.WriteStdlib(root, l, files, len(opt.Only) == 0)
	}
	if err != nil {
		return fail(err)
	}
	return 0
}
