package codegen

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/gen"
)

// Dir is the tree of a language below the root: codegen/<lang>/{fixtures,truth,_meta.json}.
func Dir(root, lang string) string { return filepath.Join(root, "codegen", lang) }

// TablesDir is where the tables of a language are.
func TablesDir(root, lang string) string { return filepath.Join(root, "templates", lang, "codegen") }

// lang is what the generator knows of a language: the hand-written file and the driver, how a function is written, and the probes.
type lang struct {
	file, driverFile string
	header           func(id string) string                                        // the imports of the hand-written file
	open, close      string                                                        // a function: open with {FN}, then the probe line and the body, then close
	probeLine        string                                                        // the line a body starts with ({FN}), if any
	indent           string                                                        // the indent of a body
	table            func(fns []string) string                                     // the table of the variants the driver runs
	probe            func(file string, src []byte, main []byte) ([]byte, []string) // the entry probes of one file
	driver           func(fns []string) []byte
	headAfterComment bool                                                // the Head lines after its leading `use` lines come after the fixture's header comment (Rust: a shared macro)
	genImport        string                                              // the import a probed generated file needs after its package clause (Go: the runtime)
	extras           func(id string, v Variant) map[string][]byte        // the manifest of Rust
	registerFiles    func(driver []byte, names []string) ([]byte, error) // the driver that registers the generated source files with the call probe
}

var langs = map[string]lang{"go": {
	file: "fixture.go", driverFile: "main.go", indent: "\t", open: "func {FN}() {", close: "}",
	header: func(id string) string {
		return "package main\n\nimport rt \"github.com/yagihash/rivus-bench/harness/rt/go\"\n"
	},
	table: func(fns []string) string {
		var b strings.Builder
		b.WriteString("\nvar flowVariants = map[string]func(){\n")
		for _, n := range fns {
			fmt.Fprintf(&b, "\t%q: %s,\n", n, n)
		}
		return b.String() + "}\n"
	},
	probe: func(file string, src, main []byte) ([]byte, []string) {
		if file == "fixture.go" {
			return gen.InsertProbes(src)
		}
		return gen.InsertProbesIn(file, src, main)
	},
	driver: goDriver, registerFiles: goRegisterFiles, genImport: "import rt \"github.com/yagihash/rivus-bench/harness/rt/go\"",
}, "dart": {
	file: "fixture.dart", driverFile: "main.dart", indent: "  ", open: "void {FN}() {", close: "}", probeLine: "@@PROBE {FN}|{FN}@@",
	header: func(id string) string { return "import 'package:rivus_bench_rt/rt.dart';\n" },
	table: func(fns []string) string {
		var e []string
		for _, n := range fns {
			e = append(e, fmt.Sprintf("'%s': %s", n, n))
		}
		return "\nfinal Map<String, dynamic Function()> flowVariants = {" + strings.Join(e, ", ") + "};\n"
	},
	probe: func(file string, src, _ []byte) ([]byte, []string) {
		if file == "fixture.dart" {
			return gen.FillProbes(src)
		}
		return gen.FillProbesFile(src, file)
	},
	driver: dartDriver, registerFiles: dartRegisterFiles,
}, "rust": {
	file: "fixture.rs", driverFile: "main.rs", indent: "    ", open: "pub(crate) fn {FN}() {", close: "}", probeLine: "@@PROBE {FN}|{FN}@@",
	header: func(id string) string {
		return "use crate::rt::{p, sink, sink_string, source, source_string};\n"
	},
	probe:  func(file string, src, _ []byte) ([]byte, []string) { return gen.FillProbesRust(src) },
	driver: rustDriver, headAfterComment: true,
	extras: func(id string, v Variant) map[string][]byte {
		m := map[string][]byte{"Cargo.toml": rustCargoToml(id, v)}
		if hasPm(v) {
			m["pm/Cargo.toml"] = []byte(pmCargoToml)
		}
		return m
	},
}}

var packageRE = regexp.MustCompile(`(?m)^package .*$`)

// fill puts the slots of a unit into lines: {T} {N} {L} {SRC} {SINK} {K} {K2} (the type's slots of the axes set), {KEY} and {OKEY} (the key
// of a keyed shape and the other one), and {I}, the first letter of the unit's type name, as a short name for a value of that type.
func fill(lines []string, s axes.TypeSlots, u Unit) []string {
	r := strings.NewReplacer("{T}", s.T, "{N}", s.N, "{L}", s.L, "{SRC}", s.Src, "{SINK}", s.Sink, "{K}", s.K, "{K2}", s.K2, "{KEY}", u.Key, "{OKEY}", u.Other(), "{I}", u.Type[:1], "{CL}", u.copySuffix())
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = r.Replace(l)
	}
	return out
}

// Fixture is one fixture of the set: its shape, its variant and the cell's id.
type Fixture struct {
	ID, Shape string
	Variant   Variant
}

// Fixtures lists the fixtures of the tables of lang (the variants with a body), in the order of its plan.
func Fixtures(lang string, tables map[string]Table) []Fixture {
	var out []Fixture
	for _, p := range PlanFor(lang) {
		for _, v := range tables[p.Shape].Variants {
			if v.NA == "" {
				out = append(out, Fixture{ID(p.Shape, v.Name), p.Shape, v})
			}
		}
	}
	return out
}

// render writes the files of one fixture, by path below its directory.
func render(l lang, name string, f Fixture) (map[string][]byte, []string) {
	var errs []string
	var b strings.Builder
	b.WriteString(l.header(f.ID))
	before, after := f.Variant.Head, []string(nil)
	if l.headAfterComment {
		n := 0
		for n < len(before) && strings.HasPrefix(before[n], "use ") {
			n++
		}
		before, after = before[:n], before[n:]
	}
	if len(before) > 0 {
		b.WriteString("\n" + strings.Join(before, "\n") + "\n")
	}
	fmt.Fprintf(&b, "\n// %s: for each unit a flow function and its control, which differs from it in one line.\n", f.ID)
	if len(after) > 0 {
		b.WriteString("\n" + strings.Join(after, "\n") + "\n")
	}
	var fns []string
	gens := make([]strings.Builder, len(f.Variant.Gen))
	for i, g := range f.Variant.Gen {
		if len(g.Head) > 0 {
			gens[i].WriteString(strings.Join(g.Head, "\n") + "\n")
		}
	}
	typed := map[string]bool{} // the types whose declarations and generated code are written: a keyed shape has a unit for each key of one type
	for _, u := range Units(f.Shape) {
		s, ok := axes.SlotsOf(name, u.Type)
		if !ok {
			return nil, append(errs, fmt.Sprintf("%s: no type slots for %s of -lang %s", f.ID, u.Type, name))
		}
		first := !typed[u.Type]
		typed[u.Type] = true
		if first && len(f.Variant.Decls) > 0 {
			b.WriteString("\n" + strings.Join(fill(f.Variant.Decls, s, u), "\n") + "\n")
		}
		for _, fn := range []struct {
			name  string
			lines []string
		}{{FlowFunc(u), f.Variant.Flow}, {CtrlFunc(u), f.Variant.Ctrl}} {
			b.WriteString("\n" + strings.ReplaceAll(l.open, "{FN}", fn.name) + "\n")
			if l.probeLine != "" {
				b.WriteString(l.indent + strings.ReplaceAll(l.probeLine, "{FN}", fn.name) + "\n")
			}
			for _, ln := range fill(fn.lines, s, u) {
				b.WriteString(l.indent + ln + "\n")
			}
			b.WriteString(l.close + "\n")
			fns = append(fns, fn.name)
		}
		for i, g := range f.Variant.Gen {
			if first {
				lines := fill(g.Lines, s, u)
				gens[i].WriteString(strings.Join(lines, "\n") + "\n")
			}
		}
	}
	if l.table != nil {
		b.WriteString(l.table(fns))
	}
	main, perrs := l.probe(l.file, []byte(b.String()), nil)
	for _, e := range perrs {
		errs = append(errs, f.ID+": "+e)
	}
	files := map[string][]byte{l.file: main, l.driverFile: l.driver(fns)}
	var sources []string // the generated files of the language of the hand-written one
	for i, g := range f.Variant.Gen {
		src := []byte(gens[i].String())
		if filepath.Ext(g.Name) == filepath.Ext(l.file) && !strings.HasPrefix(g.Name, "pm/") {
			var perrs []string
			sources = append(sources, g.Name)
			if l.genImport != "" && !bytes.Contains(src, []byte(l.genImport)) {
				src = []byte(packageRE.ReplaceAllString(string(src), "$0\n\n"+l.genImport))
			}
			if src, perrs = l.probe(g.Name, src, main); len(perrs) > 0 {
				errs = append(errs, f.ID+": "+strings.Join(perrs, "; "))
			}
		}
		if strings.HasPrefix(g.Name, "pm/") {
			src = bytes.ReplaceAll(src, []byte("@@PM_HELPERS@@"), []byte(pmHelpers))
		}
		files[g.Name] = src
	}
	if l.registerFiles != nil && len(sources) > 0 {
		d, err := l.registerFiles(files[l.driverFile], sources)
		if err != nil {
			errs = append(errs, f.ID+": "+err.Error())
		}
		files[l.driverFile] = d
	}
	if l.extras != nil {
		for n, c := range l.extras(f.ID, f.Variant) {
			files[n] = c
		}
	}
	for _, u := range Units(f.Shape) { // a mark, and the text it is searched after, are in the rendered file: not only found at take time
		s, ok := axes.SlotsOf(name, u.Type)
		if !ok {
			return nil, append(errs, fmt.Sprintf("%s: no type slots for %s of -lang %s", f.ID, u.Type, name))
		}
		file, text := l.file, files[l.file]
		if f.Variant.MarkFile != "" {
			file, text = f.Variant.MarkFile, files[f.Variant.MarkFile]
		}
		if _, err := markPos(file, text, f.Variant, s, u); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %s: %v", f.ID, u.Type, err))
		}
	}
	return files, errs
}

// copySuffix is what copies a value of the unit's type: nothing for an integer, which is copied by the assignment, and `.clone()` for a string.
func (u Unit) copySuffix() string {
	if u.Type == "string" {
		return ".clone()"
	}
	return ""
}

// Generate renders the fixtures of lang from templates/<lang>/codegen: the files by path relative to the root. With no table it renders
// nothing.
func Generate(root, name string) (map[string][]byte, []string) {
	l, ok := langs[name]
	if !ok {
		return nil, []string{fmt.Sprintf("codegen: no generator for -lang %s yet", name)}
	}
	tables, err := Load(TablesDir(root, name))
	if err != nil {
		return nil, []string{err.Error()}
	}
	if errs := Validate(name, tables); len(errs) > 0 {
		return nil, errs
	}
	files := map[string][]byte{}
	var errs []string
	for _, f := range Fixtures(name, tables) {
		fs, ferrs := render(l, name, f)
		errs = append(errs, ferrs...)
		for n, c := range fs {
			files[filepath.Join("codegen", name, "fixtures", f.ID, n)] = c
		}
	}
	return files, errs
}

// Write writes the generated files, and removes what no table makes any more (a fixture directory, or a file of one). With no files and no
// tree it writes nothing.
func Write(root, lang string, files map[string][]byte) error {
	fx := filepath.Join(Dir(root, lang), "fixtures")
	if _, err := os.Stat(fx); os.IsNotExist(err) && len(files) == 0 {
		return nil
	}
	for _, p := range stale(root, lang, files) {
		if err := os.RemoveAll(filepath.Join(root, p)); err != nil {
			return err
		}
	}
	removeEmptyDirs(fx)
	for _, p := range sortedKeys(files) {
		to := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if old, err := os.ReadFile(to); err == nil && bytes.Equal(old, files[p]) {
			continue // idempotent: an unchanged file is not touched
		}
		if err := os.WriteFile(to, files[p], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// removeEmptyDirs removes the directories below dir that have nothing in them (what a removed fixture or file leaves).
func removeEmptyDirs(dir string) {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if e.IsDir() {
			removeEmptyDirs(filepath.Join(dir, e.Name()))
			_ = os.Remove(filepath.Join(dir, e.Name())) // fails when it has something in it
		}
	}
}

// stale lists the files below codegen/<lang>/fixtures that the generation does not make.
func stale(root, lang string, files map[string][]byte) []string {
	var out []string
	fx := filepath.Join(Dir(root, lang), "fixtures")
	_ = filepath.WalkDir(fx, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if _, ok := files[rel]; !ok {
			out = append(out, rel)
		}
		return nil
	})
	return out
}

// CheckTree checks the tables, and that the committed fixtures are what a generation makes now.
func CheckTree(root, lang string) []string {
	files, errs := Generate(root, lang)
	if len(errs) > 0 {
		return errs
	}
	for _, p := range sortedKeys(files) {
		if b, err := os.ReadFile(filepath.Join(root, p)); err != nil || !bytes.Equal(b, files[p]) {
			errs = append(errs, p+": is not what `harness gen-codegen` writes")
		}
	}
	for _, p := range stale(root, lang, files) {
		errs = append(errs, p+": no table makes this file")
	}
	sort.Strings(errs)
	return errs
}

func sortedKeys[V any](m map[string]V) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
