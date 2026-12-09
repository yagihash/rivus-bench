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
	dir := fs.String("dir", "", "with ret: the return direction, combos/<lang>/return; with xmod: the callee in another module, combos/<lang>/xmod (G17); empty: the argument direction (G13)")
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
	} else if *dir == "xmod" {
		if *typ != "int" {
			fmt.Fprintln(stderr, "gen-combos: -dir xmod has no -type", *typ, "(both types are generated)")
			return 2
		}
		if err := combos.GenerateXmod(*root, *lang); err != nil {
			fmt.Fprintln(stderr, "gen-combos:", err)
			return 1
		}
		return 0
	} else if *dir != "" {
		fmt.Fprintln(stderr, "gen-combos: -dir ret, xmod or empty")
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
	return 0
}

// writeComboMeta writes combos/<lang>/_meta.json: the record of truth/<lang>/_meta.json (the toolchain the base truth was taken with, read
// from the file, so that gen-combos needs no toolchain) and the contexts.
func writeComboMeta(root, lang string) error {
	return writeComboMetaAt(root, lang, filepath.Join("combos", lang))
}

// writeComboMetaAt is writeComboMeta for the set in the directory dir (combos/<lang>, or combos/<lang>/return or combos/<lang>/xmod, which take-truth -set
// combos-ret and combos-xmod write).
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
	if filepath.Base(dir) == "xmod" { // two modules, joined by the form of each context (SPEC §8)
		m["contexts"], m["modules"], m["join"] = []string{"xmod", "xwork"}, 2, map[string]string{"xmod": "replace", "xwork": "work"}
	}
	if meta, err = truth.Canon(m); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, dir, "_meta.json"), meta, 0o644)
}
