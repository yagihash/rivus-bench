package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/toolver"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// runCombos is take-truth and check-grammar with -set combos (the fixtures of combos/<lang>/fixtures), -set combos-ret
// (combos/<lang>/return/fixtures), -set combos-xmod (combos/<lang>/xmod/fixtures, G17) and -set combos-async (combos/<lang>/async/fixtures,
// G18), -set combos-dyn (combos/<lang>/dyn/fixtures, G22) and -set combos-nest (combos/<lang>/nest/fixtures, G23) and -set combos-try (combos/<lang>/try/fixtures, TRY-a); no tree yet is not an error, nothing is done.
func runCombos(cmd, lang, root, only string, twice bool, set string, stdout, stderr *os.File) int {
	ret := set == "combos-ret"
	name, comboLang, check, takeSet, write := "combos", truth.ComboLang, truth.CheckComboFiles, truth.TakeCombos, truth.WriteCombos
	if ret {
		name, comboLang, check, takeSet, write = "combos-ret", truth.ComboRetLang, truth.CheckComboRetFiles, truth.TakeCombosRet, truth.WriteCombosRet
	}
	if set == "combos-async" {
		name, comboLang, check, takeSet, write = "combos-async", truth.ComboAsyncLang, truth.CheckComboAsyncFiles, truth.TakeCombosAsync, truth.WriteCombosAsync
	}
	if set == "combos-dyn" {
		name, comboLang, check, takeSet, write = "combos-dyn", truth.ComboDynLang, truth.CheckComboDynFiles, truth.TakeCombosDyn, truth.WriteCombosDyn
	}
	if set == "combos-nest" {
		name, comboLang, check, takeSet, write = "combos-nest", truth.ComboNestLang, truth.CheckComboNestFiles, truth.TakeCombosNest, truth.WriteCombosNest
	}
	if set == "combos-try" {
		name, comboLang, check, takeSet, write = "combos-try", truth.ComboTryLang, truth.CheckComboTryFiles, truth.TakeCombosTry, truth.WriteCombosTry
	}
	if set == "combos-xmod" {
		name, comboLang, check, takeSet, write = "combos-xmod", truth.ComboXmodLang, truth.CheckComboXmodFiles, truth.TakeCombosXmod, truth.WriteCombosXmod
	}
	base, ok := truth.Langs[lang]
	if !ok {
		fmt.Fprintln(stderr, cmd+": -set "+name+": no such -lang")
		return 2
	}
	l, err := comboLang(base)
	if err != nil {
		fmt.Fprintln(stderr, cmd+":", err)
		return 2
	}
	if cmd == "check-grammar" {
		if errs := check(root, lang); len(errs) > 0 {
			for _, e := range errs {
				fmt.Fprintln(stderr, e)
			}
			fmt.Fprintf(stderr, "check-grammar %s -set "+name+": %d problem(s)\n", lang, len(errs))
			return 1
		}
		fmt.Fprintf(stdout, "check-grammar %s -set "+name+": ok\n", lang)
		return 0
	}
	metaPath := toolver.MetaPath(root, "combos", lang)
	if ret {
		metaPath = filepath.Join(root, "combos", lang, "return", "_meta.json")
	}
	if set == "combos-async" {
		metaPath = filepath.Join(root, "combos", lang, "async", "_meta.json")
	}
	if set == "combos-dyn" {
		metaPath = filepath.Join(root, "combos", lang, "dyn", "_meta.json")
	}
	if set == "combos-nest" {
		metaPath = filepath.Join(root, "combos", lang, "nest", "_meta.json")
	}
	if set == "combos-try" {
		metaPath = filepath.Join(root, "combos", lang, "try", "_meta.json")
	}
	if set == "combos-xmod" {
		metaPath = filepath.Join(root, "combos", lang, "xmod", "_meta.json")
	}
	toolver.Warn(stderr, lang, metaPath)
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
	files, err := takeSet(root, l, opt)
	if err == nil && twice {
		var again map[string][]byte
		if again, err = takeSet(root, l, opt); err == nil {
			err = truth.Same(files, again)
		}
	}
	if err == nil {
		err = write(root, lang, files)
	}
	if err == nil && ret && len(opt.Only) == 0 {
		err = writeComboMetaAt(root, lang, filepath.Join("combos", lang, "return"))
	}
	if err == nil && set == "combos-xmod" && len(opt.Only) == 0 && len(files) > 0 {
		err = writeComboMetaAt(root, lang, filepath.Join("combos", lang, "xmod"))
	}
	if err == nil && set == "combos-async" && len(opt.Only) == 0 && len(files) > 0 {
		err = writeComboMetaAt(root, lang, filepath.Join("combos", lang, "async"))
	}
	if err == nil && set == "combos-dyn" && len(opt.Only) == 0 && len(files) > 0 {
		err = writeComboMetaAt(root, lang, filepath.Join("combos", lang, "dyn"))
	}
	if err == nil && set == "combos-nest" && len(opt.Only) == 0 && len(files) > 0 {
		err = writeComboMetaAt(root, lang, filepath.Join("combos", lang, "nest"))
	}
	if err == nil && set == "combos-try" && len(opt.Only) == 0 && len(files) > 0 {
		err = writeComboMetaAt(root, lang, filepath.Join("combos", lang, "try"))
	}
	if err != nil {
		fmt.Fprintln(stderr, "take-truth "+lang+" -set "+name+":", err)
		return 1
	}
	if lang == "rust" {
		fmt.Fprintf(stderr, "take-truth rust -set "+name+": took %d fixtures, left %d as committed (the `arch` rows of other machines than %s are taken on CI)\n", opt.Stats.Taken, opt.Stats.Left, table.HostArch())
	}
	return 0
}
