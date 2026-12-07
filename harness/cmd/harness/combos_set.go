package main

import (
	"fmt"
	"github.com/yagihash/rivus-bench/harness/toolver"
	"os"

	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// runCombos is take-truth and check-grammar with -set combos: the fixtures of combos/<lang>/fixtures (docs/G13-PLAN.md §2.3).
func runCombos(cmd, lang, root, only string, twice bool, stdout, stderr *os.File) int {
	base, ok := truth.Langs[lang]
	if !ok {
		fmt.Fprintln(stderr, cmd+": -set combos: only -lang go is supported so far")
		return 2
	}
	l, err := truth.ComboLang(base)
	if err != nil {
		fmt.Fprintln(stderr, cmd+":", err)
		return 2
	}
	if cmd == "check-grammar" {
		if errs := truth.CheckComboFiles(root, lang); len(errs) > 0 {
			for _, e := range errs {
				fmt.Fprintln(stderr, e)
			}
			fmt.Fprintf(stderr, "check-grammar %s -set combos: %d problem(s)\n", lang, len(errs))
			return 1
		}
		fmt.Fprintf(stdout, "check-grammar %s -set combos: ok\n", lang)
		return 0
	}
	toolver.Warn(stderr, lang, toolver.MetaPath(root, "combos", lang))
	opt := truth.TakeOptions{Only: truth.SplitOnly(only), Stats: &truth.TakeStats{}}
	if twice {
		b, err := truth.NewBuilds()
		if err != nil {
			fmt.Fprintln(stderr, "take-truth:", err)
			return 1
		}
		defer b.Close()
		opt.Builds = b
	}
	files, err := truth.TakeCombos(root, l, opt)
	if err == nil && twice {
		var again map[string][]byte
		if again, err = truth.TakeCombos(root, l, opt); err == nil {
			err = truth.Same(files, again)
		}
	}
	if err == nil {
		err = truth.WriteCombos(root, lang, files)
	}
	if err != nil {
		fmt.Fprintln(stderr, "take-truth "+lang+" -set combos:", err)
		return 1
	}
	if lang == "rust" {
		fmt.Fprintf(stderr, "take-truth rust -set combos: took %d fixtures, left %d as committed (the `arch` rows of other machines than %s are taken on CI)\n", opt.Stats.Taken, opt.Stats.Left, table.HostArch())
	}
	return 0
}
