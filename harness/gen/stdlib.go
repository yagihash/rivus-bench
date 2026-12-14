package gen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yagihash/rivus-bench/harness/table"
)

// The stdlib set (stdlib/<lang>/<kind>/) is the fixtures of the std tables: one fixture per kind, made of the variant functions of the
// entries of templates/<lang>/stdlib/<kind>.json (table.LoadStdlib) and no template of its own. Its files are fixture.<ext>,
// main.<ext>, Rust's Cargo.toml and Dart's stdlib/dart/pubspec.yaml. With no table nothing is written.

// stdlibHead is the fixture before its variants: the imports (the entries' pkgs) and an empty fixture(), in the language's form.
func stdlibHead(lang string, ms []table.Meaning) string {
	pkgs := []string{}
	for _, m := range ms {
		if !slices.Contains(pkgs, m.Pkg) {
			pkgs = append(pkgs, m.Pkg)
		}
	}
	switch lang {
	case "go":
		pkgs = append(pkgs, `rt "github.com/yagihash/rivus-bench/harness/rt/go"`)
		for i, p := range pkgs {
			if !strings.Contains(p, " ") {
				pkgs[i] = `"` + p + `"`
			}
		}
		slices.SortFunc(pkgs, func(a, b string) int {
			return strings.Compare(strings.Fields(a)[len(strings.Fields(a))-1], strings.Fields(b)[len(strings.Fields(b))-1])
		})
		return "package main\n\nimport (\n\t" + strings.Join(pkgs, "\n\t") + "\n)\n\nfunc fixture() {\n\trt.T(1)\n\trt.T(9)\n}\n"
	case "dart":
		imp := "import 'package:rivus_bench_rt/rt.dart';\n"
		for _, p := range pkgs {
			if p != "dart:core" {
				imp += "import '" + p + "';\n"
			}
		}
		return imp + "\nvoid fixture() {\n  " + probe("fixture") + "\n  t(1);\n  t(9);\n}\n"
	}
	return "use crate::rt::{p, t};\n\npub fn fixture() {\n    " + probe("fixture") + "\n    t(1);\n    t(9);\n}\n"
}

// StdlibFiles renders the files of stdlib/<lang> (paths relative to it) from the tables, and returns the entries of each kind with the
// problems found. A kind has a fixture when its table file exists.
func StdlibFiles(root, lang string) (files map[string][]byte, tables map[string][]table.Meaning, errs []string) {
	files, tables = map[string][]byte{}, map[string][]table.Meaning{}
	for _, kind := range table.StdKinds {
		path := filepath.Join(root, "templates", lang, "stdlib", kind+".json")
		if _, err := os.Stat(path); err != nil {
			continue
		}
		ms, err := table.LoadStdlib(path, kind)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		tables[kind] = ms
		errs = append(errs, table.CheckStdlib(kind, ms)...)
		var variants []string
		for _, m := range ms {
			// the control of every entry is ctrl_1, and a kind's fixture has many entries: ctrl_1_<flow id> tells them apart (Rust's driver finds a control by ctrl_<digits>[_name])
			ctrl := "ctrl_1_" + strings.TrimPrefix(table.FuncName(m.Flows[0].ID), "flow_")
			for _, v := range VariantsOf(lang, m) {
				variants = append(variants, strings.ReplaceAll(v, table.CtrlName, ctrl))
			}
		}
		src, err := Render(kind, stdlibHead(lang, ms), table.Row{})
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		built, problems := build(lang, src, variants)
		for _, p := range problems {
			errs = append(errs, kind+": "+p)
		}
		for name, data := range built {
			files[kind+"/"+name] = data
		}
		if lang == "rust" {
			files[kind+"/Cargo.toml"] = cargoToml(kind, nil) // the crate is named after the kind: table.StdKinds are valid Cargo names (TestStdKindsAreCargoNames)
		}
	}
	if lang == "dart" && len(files) > 0 {
		files["pubspec.yaml"] = []byte(dartPubspec)
	}
	return files, tables, errs
}

// GenerateStdlib is `harness gen-stdlib`: it writes stdlib/<lang>/<kind>/ and removes the files there that no table makes.
func GenerateStdlib(root, lang string) []string {
	files, tables, errs := StdlibFiles(root, lang)
	if len(errs) > 0 {
		return errs
	}
	out := filepath.Join(root, "stdlib", lang)
	for kind := range tables { // a kind's directory is written afresh
		if err := os.RemoveAll(filepath.Join(out, kind)); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for name, data := range files {
		p := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err == nil {
			err = os.WriteFile(p, data, 0o644)
		} else {
			errs = append(errs, err.Error())
		}
	}
	return errs
}

// CheckStdlibTree is check-grammar -set stdlib: the tables are well formed, each kind has all four claims, and the committed
// stdlib/<lang>/<kind>/ is what the tables generate (nothing missing, changed or left over).
func CheckStdlibTree(root, lang string) []string {
	files, tables, errs := StdlibFiles(root, lang)
	for name, want := range files {
		if got, err := os.ReadFile(filepath.Join(root, "stdlib", lang, name)); err != nil || !bytes.Equal(got, want) {
			errs = append(errs, fmt.Sprintf("stdlib/%s/%s: is not what gen-stdlib generates", lang, name))
		}
	}
	for _, kind := range table.StdKinds {
		if _, ok := tables[kind]; ok {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, "stdlib", lang, kind)); err == nil {
			errs = append(errs, fmt.Sprintf("stdlib/%s/%s: there is no templates/%s/stdlib/%s.json", lang, kind, lang, kind))
		}
	}
	slices.Sort(errs)
	return errs
}
