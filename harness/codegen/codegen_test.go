package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fullRustPlan makes the Rust plan the full one of 30 cells for a test (the real one grows as its shapes and mechanisms are delivered).
func fullRustPlan(t *testing.T) {
	t.Helper()
	mechs := rustMechanisms
	t.Cleanup(func() { rustMechanisms = mechs })
	rustMechanisms = []string{"macro-rules", "macro-item", "macro-collapse", "derive"}
}

func TestPlanCounts(t *testing.T) {
	fullRustPlan(t)
	for lang, want := range map[string]int{"rust": 30, "dart": 18, "go": 18} {
		n := 0
		for _, p := range PlanFor(lang) {
			n += len(p.Mechanisms)
		}
		if n != want {
			t.Errorf("%s has %d cells, want %d", lang, n, want)
		}
	}
	if len(PlanFor("perl")) != 0 {
		t.Error("a plan for a language that has none")
	}
}

func TestUnits(t *testing.T) {
	var got []string
	for _, u := range Units("encode") {
		got = append(got, RowID(u, true), RowID(u, false), FlowFunc(u))
	}
	if strings.Join(got, " ") != "int--alpha--flow int--alpha--ctrl flow_int_alpha int--beta--flow int--beta--ctrl flow_int_beta string--alpha--flow string--alpha--ctrl flow_string_alpha string--beta--flow string--beta--ctrl flow_string_beta" {
		t.Errorf("keyed units: %v", got)
	}
	if u := Units("passthru"); len(u) != 2 || RowID(u[1], false) != "string--ctrl" || u[0].Other() != "alpha" {
		t.Errorf("units: %v", u)
	}
	if u := Units("encode")[0]; u.Other() != "beta" {
		t.Errorf("other key: %q", u.Other())
	}
}

func v(mod func(*Variant)) Variant {
	x := Variant{Name: "macro-rules", Head: []string{"macro_rules! id { ($e:expr) => { $e }; }"},
		Flow: []string{"let s = {SRC};", "{SINK}(id!(s));"}, Ctrl: []string{"let s = {SRC};", "{SINK}(id!({K}));"}, Mark: "id!("}
	mod(&x)
	return x
}

func TestValidate(t *testing.T) {
	fullRustPlan(t)
	cases := []struct {
		name string
		t    Table
		want string
	}{
		{"fine", Table{"passthru", []Variant{v(func(*Variant) {}), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, ""},
		{"unknown shape", Table{"nope", nil}, "nope: no such shape"},
		{"missing mechanism", Table{"passthru", []Variant{v(func(*Variant) {})}}, "the variants are [macro-rules]"},
		{"no mark", Table{"passthru", []Variant{v(func(x *Variant) { x.Mark = "" }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "no mark"},
		{"source in a gen file", Table{"passthru", []Variant{v(func(x *Variant) {
			x.Gen = []GenFile{{Name: "g.rs", Lines: []string{"let a = source();"}}}
		}), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "they stay in the hand-written file"},
		{"sink slot in a gen file", Table{"passthru", []Variant{v(func(x *Variant) {
			x.Gen = []GenFile{{Name: "g.rs", Head: []string{"{SINK}"}}}
		}), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "they stay in the hand-written file"},
		{"key slot in an unkeyed shape", Table{"passthru", []Variant{v(func(x *Variant) { x.Decls = []string{"{KEY}"} }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "is for a keyed shape"},
		{"two lines changed", Table{"passthru", []Variant{v(func(x *Variant) { x.Ctrl = []string{"let s = {K};", "{SINK}(id!({K}));"} }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "differs from flow in 2 lines"},
		{"gen file outside", Table{"passthru", []Variant{v(func(x *Variant) { x.Gen = []GenFile{{Name: "../x"}} }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "not a path below the fixture"},
		{"mark file not a gen file", Table{"passthru", []Variant{v(func(x *Variant) { x.MarkFile = "x.rs" }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "is not a gen file"},
		{"gen file named as the hand-written file", Table{"passthru", []Variant{v(func(x *Variant) { x.Gen = []GenFile{{Name: "fixture.rs"}} }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "name of a file that the generator writes itself"},
		{"gen file named as the driver", Table{"passthru", []Variant{v(func(x *Variant) { x.Gen = []GenFile{{Name: "./main.rs"}} }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "name of a file that the generator writes itself"},
		{"gen file named Cargo.toml", Table{"passthru", []Variant{v(func(x *Variant) { x.Gen = []GenFile{{Name: "Cargo.toml"}} }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "name of a file that the generator writes itself"},
		{"two gen files of one name", Table{"passthru", []Variant{v(func(x *Variant) { x.Gen = []GenFile{{Name: "g.rs"}, {Name: "g.rs"}} }), {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "two gen files are named"},
		{"n/a with a body", Table{"passthru", []Variant{{Name: "macro-rules", NA: "r", Mark: "x"}, {Name: "macro-item", NA: "r"}, {Name: "derive", NA: "r"}}}, "n_a has nothing else"},
	}
	for _, c := range cases {
		got := strings.Join(Validate("rust", map[string]Table{c.t.Shape: c.t}), "\n")
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
	}
}

func writeTable(t *testing.T, root, lang, shape, text string) {
	t.Helper()
	dir := TablesDir(root, lang)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, shape+".json"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// a Go table with a generated file: the fixture has a hand-written file, a generated one and the driver.
const goTable = `{"shape":"passthru","variants":[
 {"name":"generate-func","decls":["type box{N} struct{ v {T} }","func (b box{N}) Get() {T} {","\treturn b.v","}"],
  "flow":["b := box{N}{v: {SRC}}","{SINK}(copy{N}(b).v)"],"ctrl":["b := box{N}{v: {SRC}}","{SINK}(copy{N}(box{N}{v: {K}}).v)"],
  "gen":[{"name":"fixture_gen.go","head":["// Code generated by gen; DO NOT EDIT.","package main"],"lines":["func copy{N}(b box{N}) box{N} {","\treturn box{N}{v: b.v}","}"]}],
  "mark":"func copy{N}(","mark_file":"fixture_gen.go"},
 {"name":"generate-method","n_a":"r"}]}`

func TestGenerateGo(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "go", "passthru", goTable)
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	dir := "codegen/go/fixtures/passthru--generate-func/"
	fx, gen := string(files[dir+"fixture.go"]), string(files[dir+"fixture_gen.go"])
	for _, want := range []string{"func flow_int()", "func ctrl_string()", "b := boxInt{v: source()}", "sinkString(copyString(boxString{v: \"c20\"}).v)", "\"flow_int\": flow_int,", `rt.P("fixture.go:`} {
		if !strings.Contains(fx, want) {
			t.Errorf("fixture.go lacks %q:\n%s", want, fx)
		}
	}
	if !strings.HasPrefix(gen, "// Code generated by gen; DO NOT EDIT.\npackage main\n") || !strings.Contains(gen, "func copyInt(b boxInt) boxInt") || !strings.Contains(gen, "func copyString(") {
		t.Errorf("fixture_gen.go:\n%s", gen)
	}
	if !strings.Contains(string(files[dir+"main.go"]), "Code generated by harness gen-codegen") {
		t.Error("the driver does not name the generator")
	}
	if !strings.Contains(string(files[dir+"main.go"]), `var _ = rt.SetExtraFiles("fixture_gen.go")`) {
		t.Error("the driver does not register the generated file with the call probe")
	}
	if _, ok := files["codegen/go/fixtures/passthru--generate-method/fixture.go"]; ok {
		t.Error("an n_a variant has a fixture")
	}
}

const rustTable = `{"shape":"encode","variants":[
 {"name":"macro-rules","head":["macro_rules! enc { ($v:expr, $k:expr) => { format!(\"{}:{:?}\", $k, $v) }; }"],
  "flow":["let s = {SRC};","{SINK}(enc!(s, \"{KEY}\"))"],"ctrl":["let s = {SRC};","{SINK}(enc!({K}, \"{KEY}\"))"],"mark":"enc!("},
 {"name":"macro-item","n_a":"r"},
 {"name":"derive","decls":["#[derive(Enc)] struct E{N}({T});"],"flow":["let s = {SRC};","{SINK}(s)"],"ctrl":["let s = {SRC};","{SINK}({K})"],
  "gen":[{"name":"pm/src/lib.rs","head":["@@PM_HELPERS@@"]}],"mark":"Enc"}]}`

func TestGenerateRustKeyedAndPm(t *testing.T) {
	fullRustPlan(t)
	root := t.TempDir()
	writeTable(t, root, "rust", "encode", strings.Replace(rustTable, `"name":"macro-item","n_a":"r"}`, `"name":"macro-item","n_a":"r"},{"name":"x"`, 0))
	files, errs := Generate(root, "rust")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	dir := "codegen/rust/fixtures/encode--macro-rules/"
	fx := string(files[dir+"fixture.rs"])
	for _, want := range []string{"pub(crate) fn flow_int_alpha() {", "pub(crate) fn ctrl_string_beta() {", `enc!(s, "alpha")`, `enc!(20, "beta")`, "macro_rules! enc"} {
		if !strings.Contains(fx, want) {
			t.Errorf("fixture.rs lacks %q:\n%s", want, fx)
		}
	}
	if n := strings.Count(string(files[dir+"main.rs"]), "&fixture::"); n != 8 {
		t.Errorf("the driver runs %d functions, want 8", n)
	}
	if strings.Contains(string(files[dir+"Cargo.toml"]), "pm =") {
		t.Error("macro-rules has a pm dependency")
	}
	d := "codegen/rust/fixtures/encode--derive/"
	if n := strings.Count(string(files[d+"fixture.rs"]), "struct EInt("); n != 1 {
		t.Errorf("the type of a keyed shape is declared %d times, want once for its two keys", n)
	}
	if !strings.Contains(string(files[d+"Cargo.toml"]), "[dependencies]\npm = { path = \"pm\" }") || files[d+"pm/src/lib.rs"] == nil || !strings.Contains(string(files[d+"pm/Cargo.toml"]), "proc-macro = true") {
		t.Errorf("the derive fixture lacks its pm crate:\n%s", files[d+"Cargo.toml"])
	}
	if pm := string(files[d+"pm/src/lib.rs"]); !strings.Contains(pm, "fn name_of(input: TokenStream)") || !strings.Contains(pm, "fn probe(") || strings.Contains(pm, "@@PM_HELPERS@@") {
		t.Errorf("the shared helpers are not in the pm crate:\n%s", pm)
	}
}

func TestGenerateDart(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "dart", "passthru", `{"shape":"passthru","variants":[
 {"name":"part-fn","head":["part 'fixture.g.dart';"],"decls":["class Box{N} { final {T} v; Box{N}(this.v); }"],
  "flow":["final b = Box{N}({SRC});","{SINK}(copy{N}(b).v);"],"ctrl":["final b = Box{N}({SRC});","{SINK}(copy{N}(Box{N}({K})).v);"],
  "gen":[{"name":"fixture.g.dart","head":["// GENERATED CODE - DO NOT MODIFY BY HAND","part of 'fixture.dart';"],"lines":["Box{N} copy{N}(Box{N} b) {","  @@PROBE copy{N}|copy{N}@@","  return Box{N}(b.v);","}"]}],
  "mark":"copy{N}(Box","mark_file":"fixture.g.dart"},{"name":"part-mixin","n_a":"r"}]}`)
	files, errs := Generate(root, "dart")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	dir := "codegen/dart/fixtures/passthru--part-fn/"
	g := string(files[dir+"fixture.g.dart"])
	if !strings.Contains(g, "part of 'fixture.dart';") || strings.Contains(g, "@@PROBE") || !strings.Contains(g, "fixture.g.dart:") {
		t.Errorf("fixture.g.dart:\n%s", g)
	}
	if !strings.Contains(string(files[dir+"fixture.dart"]), "part 'fixture.g.dart';") {
		t.Error("no part directive")
	}
}

// A mark_after (or a mark) that is not in the rendered file fails at generation, not only at take time; a `$` name is fine.
func TestGenerateMarkAfterMustRender(t *testing.T) {
	table := func(after string) string {
		return `{"shape":"passthru","variants":[{"name":"part-fn","n_a":"r"},
 {"name":"part-mixin","head":["part 'fixture.g.dart';"],"decls":["class Box{N} with _$Box{N}Mixin {}"],
  "flow":["final a = {SRC};","{SINK}(Box{N}().f(a));"],"ctrl":["final a = {SRC};","{SINK}(Box{N}().f({K}));"],
  "gen":[{"name":"fixture.g.dart","head":["part of 'fixture.dart';"],"lines":["mixin _$Box{N}Mixin {","  {T} f({T} v) {","    @@PROBE f|f@@","    return v;","  }","}"]}],
  "mark":"{T} f(","mark_after":"` + after + `","mark_file":"fixture.g.dart"}]}`
	}
	root := t.TempDir()
	writeTable(t, root, "dart", "passthru", table("mixin _$Box{N}Mixin {"))
	if _, errs := Generate(root, "dart"); len(errs) > 0 {
		t.Fatal(errs)
	}
	writeTable(t, root, "dart", "passthru", table("mixin _$Nope{N}Mixin {"))
	if _, errs := Generate(root, "dart"); len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), "mark_after") {
		t.Errorf("a mark_after that is not rendered: %v", errs)
	}
}

// Writing twice settles in the same state; a fixture or a file that no table makes any more is removed; a hand edit is seen.
func TestWriteIsIdempotentAndRemovesStale(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "go", "passthru", goTable)
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	staleDir := filepath.Join(root, "codegen", "go", "fixtures", "old--one")
	staleFile := filepath.Join(root, "codegen", "go", "fixtures", "passthru--generate-func", "old.go")
	for _, d := range []string{staleDir, filepath.Dir(staleFile)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{filepath.Join(staleDir, "x.go"), staleFile} {
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if errs := CheckTree(root, "go"); len(errs) != 5 {
		t.Fatalf("stale files are not seen: %v", errs)
	}
	for i := 0; i < 2; i++ {
		if err := Write(root, "go", files); err != nil {
			t.Fatal(err)
		}
		if errs := CheckTree(root, "go"); len(errs) > 0 {
			t.Fatalf("pass %d: %v", i, errs)
		}
	}
	for _, p := range []string{staleDir, staleFile} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s stays", p)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "codegen/go/fixtures/passthru--generate-func/fixture_gen.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if errs := CheckTree(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], "is not what") {
		t.Errorf("a hand edit is not seen: %v", errs)
	}
}

func TestNoTableNoFixtures(t *testing.T) {
	root := t.TempDir()
	files, errs := Generate(root, "go")
	if len(files) != 0 || len(errs) != 0 {
		t.Fatal(files, errs)
	}
	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "codegen")); err == nil {
		t.Error("codegen/ was made")
	}
	if _, errs := Generate(root, "perl"); len(errs) != 1 {
		t.Errorf("a language with no generator: %v", errs)
	}
}

// A Dart driver without the anchor that the part files are registered at fails, instead of being left as it is.
func TestDartRegisterFilesNeedsAnchor(t *testing.T) {
	out, err := dartRegisterFiles([]byte("runFlows(flows: flowVariants)"), []string{"fixture.g.dart"})
	if err != nil || !strings.Contains(string(out), "extraFiles: ['fixture.g.dart']") {
		t.Errorf("with the anchor: %s %v", out, err)
	}
	if _, err := dartRegisterFiles([]byte("main() {}"), []string{"fixture.g.dart"}); err == nil {
		t.Error("no anchor, no error")
	}
}

// A type that the language has no slots for is an error of the generation, not an empty slot set.
func TestRenderNoSlotsIsAnError(t *testing.T) {
	_, errs := render(langs["go"], "nolang", Fixture{ID: "passthru--x", Shape: "passthru"})
	if len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), "no type slots") {
		t.Errorf("errs: %v", errs)
	}
}

// Rust puts the Head lines after the leading `use` lines below the header comment (a shared macro must follow it); Go keeps all of Head above it.
func TestRenderHeadAfterComment(t *testing.T) {
	v := Variant{Name: "x", Head: []string{"use std::fmt;", "use std::io;", "macro_rules! m { () => {}; }"}}
	fx := Fixture{ID: "passthru--x", Shape: "passthru", Variant: v}
	pos := func(lang string) (use, comment, macro int) {
		files, errs := render(langs[lang], lang, fx)
		if len(errs) > 0 {
			t.Fatalf("%s: %v", lang, errs)
		}
		s := string(files[langs[lang].file])
		return strings.Index(s, "use std::io;"), strings.Index(s, "// passthru--x: for each unit"), strings.Index(s, "macro_rules!")
	}
	use, comment, macro := pos("rust")
	if use < 0 || comment < 0 || macro < 0 || !(use < comment && comment < macro) {
		t.Errorf("rust: use %d, comment %d, macro %d: want use < comment < macro", use, comment, macro)
	}
}
