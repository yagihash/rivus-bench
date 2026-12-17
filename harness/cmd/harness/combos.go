package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yagihash/rivus-bench/harness/combos"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// runGenCombos is `harness gen-combos -lang L [-root dir]`: it writes combos/<lang>/reps.json.
// With context templates (Go, Dart, Rust) it also writes combos/<lang>/fixtures.
func runGenCombos(args []string, stderr *os.File) int {
	fs := flag.NewFlagSet("gen-combos", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	typ := fs.String("type", "int", "with string: write only combos/<lang>/reps-string.json (G13-STR); the fixtures and the truth are not generated from it yet")
	dir := fs.String("dir", "", "ret: the return direction, combos/<lang>/return; xmod: a callee in another module, combos/<lang>/xmod (G17); async, dyn, nest, try: the trees combos/<lang>/async, dyn, nest (G18, G22, G23); empty: the argument direction (G13)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *lang != "go" && *lang != "dart" && *lang != "rust" {
		fmt.Fprintln(stderr, "gen-combos: -lang go, dart or rust is required")
		return 2
	}
	if *dir == "ret" {
		if *typ != "int" {
			fmt.Fprintln(stderr, "gen-combos: -dir ret has no -type", *typ, "(the return direction is int only)")
			return 2
		}
		if err := combos.GenerateReturn(*root, *lang); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
		return 0
	} else if *dir == "xmod" { // G17: a callee in another module
		if *typ != "int" {
			fmt.Fprintln(stderr, "gen-combos: -dir xmod has no -type", *typ, "(both types are generated from reps.json and reps-string.json)")
			return 2
		}
		if err := combos.GenerateXmod(*root, *lang); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
		return 0
	} else if *dir == "async" || *dir == "dyn" || *dir == "nest" || *dir == "try" { // G18: the body runs in an async or concurrent callee; G22: the callee is reached by a dynamic call; G23: a context inside a context
		if *typ != "int" {
			fmt.Fprintln(stderr, "gen-combos: -dir", *dir, "has no -type", *typ, "(both types are generated from reps.json and reps-string.json)")
			return 2
		}
		if err := combos.GenerateTree(*root, *lang, *dir); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
		return 0
	} else if *dir != "" {
		fmt.Fprintln(stderr, "gen-combos: -dir ret, xmod, async, dyn, nest, try or empty")
		return 2
	}
	if *typ == "string" {
		if err := combos.WriteOf(*root, *lang, "string"); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
		return 0
	} else if *typ != "int" {
		fmt.Fprintln(stderr, "gen-combos: -type int or string")
		return 2
	}
	if err := combos.Write(*root, *lang); err != nil {
		fmt.Fprintln(stderr, "gen-combos:", err)
		return 1
	}
	if err := combos.GenerateFixtures(*root, *lang); err != nil {
		fmt.Fprintln(stderr, "gen-combos:", err)
		return 1
	}
	if *lang == "dart" {
		if err := combos.GenerateDartFixtures(*root); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
	}
	if err := writeComboMeta(*root, *lang); err != nil {
		fmt.Fprintln(stderr, "gen-combos:", err)
		return 1
	}
	if _, err := os.Stat(filepath.Join(*root, "combos", *lang, "xmod")); err == nil { // G17: the toolchain record of the other-module set
		if err := writeComboMetaAt(*root, *lang, filepath.Join("combos", *lang, "xmod")); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
	}
	if _, err := os.Stat(filepath.Join(*root, "combos", *lang, "async")); err == nil { // G18: the toolchain record of the async set
		if err := writeComboMetaAt(*root, *lang, filepath.Join("combos", *lang, "async")); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
	}
	if _, err := os.Stat(filepath.Join(*root, "combos", *lang, "dyn")); err == nil { // G22: the toolchain record of the dyn set
		if err := writeComboMetaAt(*root, *lang, filepath.Join("combos", *lang, "dyn")); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
	}
	if _, err := os.Stat(filepath.Join(*root, "combos", *lang, "nest")); err == nil { // G23: the toolchain record of the nest set
		if err := writeComboMetaAt(*root, *lang, filepath.Join("combos", *lang, "nest")); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
	}
	if _, err := os.Stat(filepath.Join(*root, "combos", *lang, "try")); err == nil { // TRY-a: the toolchain record of the try set
		if err := writeComboMetaAt(*root, *lang, filepath.Join("combos", *lang, "try")); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
	}
	return 0
}

// writeComboMeta writes combos/<lang>/_meta.json: the record of truth/<lang>/_meta.json (the toolchain the base truth was taken with, read
// from the file, so that gen-combos needs no toolchain) and the contexts.
func writeComboMeta(root, lang string) error {
	return writeComboMetaAt(root, lang, filepath.Join("combos", lang))
}

// writeComboMetaAt is writeComboMeta for the set in the directory dir (combos/<lang>, or combos/<lang>/return, which take-truth -set
// combos-ret writes).
func writeComboMetaAt(root, lang, dir string) error {
	meta, err := os.ReadFile(filepath.Join(root, "truth", lang, "_meta.json"))
	if err != nil {
		return err
	}
	m, err := combos.Meta(root, lang, meta)
	if err != nil {
		return err
	}
	if filepath.Base(dir) == "return" { // the return direction lists the contexts of its own templates
		m["contexts"] = combos.RetContexts(root, lang)
	}
	if filepath.Base(dir) == "async" { // G18: the async contexts of the language
		m["contexts"] = combos.AsyncContexts(lang)
	}
	if filepath.Base(dir) == "dyn" { // G22: the dyn contexts of the language
		m["contexts"] = combos.DynContexts(lang)
	}
	if filepath.Base(dir) == "nest" { // G23: the ordered pairs of sync contexts of the language
		m["contexts"] = combos.NestContexts(lang)
	}
	if filepath.Base(dir) == "try" { // TRY-a: the try contexts of the language
		m["contexts"] = combos.TryContexts(lang)
	}
	if filepath.Base(dir) == "xmod" { // G17: two modules, joined by the manifest (SPEC §8)
		m["contexts"], m["modules"], m["join"] = combos.XmodContexts(lang), 2, combos.XmodJoin(lang)
	}
	if meta, err = truth.Canon(m); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, dir, "_meta.json"), meta, 0o644)
}
