package codegen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/truth"
)

func TestGenPos(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fixture_gen.go"), []byte("package main\n\nfunc a() {}\n\n\tfunc copyInt() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, _ := axes.SlotsOf("go", "int")
	u := Unit{Type: "int"}
	got, err := genPos(dir, "fixture.go", nil, Variant{Mark: "func copy{N}(", MarkFile: "fixture_gen.go"}, s, u)
	if err != nil || got != "fixture_gen.go:5:2" {
		t.Errorf("a mark in a gen file: %q %v", got, err)
	}
	got, err = genPos(dir, "fixture.rs", []byte("fn x() {\n  enc!(1)\n}\n"), Variant{Mark: "enc!("}, s, u)
	if err != nil || got != "fixture.rs:2:3" {
		t.Errorf("a mark in the hand-written file: %q %v", got, err)
	}
	if _, err := genPos(dir, "fixture.go", []byte("package main\n"), Variant{Mark: "nope"}, s, u); err == nil || !strings.Contains(err.Error(), "is not in fixture.go") {
		t.Errorf("a mark that is not there: %v", err)
	}
}

// flowFile is the flow file of a fixture of a keyed shape, with the control of the string--beta pair at the given positions.
func flowFile(f Fixture, ctrlSource, ctrlSink string) string {
	var out string
	for i, u := range Units(f.Shape) {
		for j, flow := range []bool{true, false} {
			fn := CtrlFunc(u)
			if flow {
				fn = FlowFunc(u)
			}
			src, sink := "fixture.go:"+itoa(10*i+5*j+1)+":7", "fixture.go:"+itoa(10*i+5*j+3)+":2"
			if !flow && u.Name() == "string--beta" {
				src, sink = ctrlSource, ctrlSink
			}
			b, _ := truth.Canon(Row{Fixture: f.ID, Flow: flow, Func: fn, Gen: "fixture_gen.go:3:1", ID: RowID(u, flow), Key: u.Key, Mechanism: f.Variant.Name, Pair: PairID(f.ID, u), Shape: f.Shape, Sink: sink, Source: src, Type: u.Type})
			out += string(b)
		}
	}
	return out
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// The check of the committed truth names a control that has the (source, sink) of a flow row of its file, and a row that is missing, and
// passes on the eight rows of a keyed shape.
func TestCheckTruth(t *testing.T) {
	defer func(n int) { goShapes = n }(goShapes)
	goShapes = 9 // encode is a shape of a later part of the Go plan
	root := t.TempDir()
	tbl := `{"shape":"encode","variants":[
 {"name":"generate-func","decls":["type t{N} struct{ v {T} }"],"flow":["a := {SRC}","b := {K}","_, _ = a, b","{SINK}(a)"],"ctrl":["a := {SRC}","b := {K}","_, _ = a, b","{SINK}(b)"],
  "mark":"type t","head":[]},{"name":"generate-method","n_a":"r"}]}`
	writeTable(t, root, "go", "encode", tbl)
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	f := Fixtures("go", mustLoad(t, root))[0]
	write := func(flow string) {
		t.Helper()
		if err := WriteTruth(root, "go", map[string][]byte{f.ID + ".flow.jsonl": []byte(flow), f.ID + ".calls.jsonl": nil}); err != nil {
			t.Fatal(err)
		}
	}
	write(flowFile(f, "fixture.go:70:7", "fixture.go:72:2"))
	if errs := CheckTruth(root, "go"); len(errs) != 0 {
		t.Fatalf("a clean file of 8 rows: %v", errs)
	}
	if n := strings.Count(flowFile(f, "x", "y"), "\n"); n != 8 {
		t.Fatalf("the keyed fixture has %d rows", n)
	}
	write(flowFile(f, "fixture.go:31:7", "fixture.go:33:2")) // the pair of string--beta--flow
	errs = CheckTruth(root, "go")
	if len(errs) != 1 || !strings.Contains(errs[0], "string--beta--ctrl") {
		t.Fatalf("a control with the pair of a flow row: %v", errs)
	}
	write(strings.SplitAfter(flowFile(f, "fixture.go:70:7", "fixture.go:72:2"), "\n")[0])
	if errs := CheckTruth(root, "go"); len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), "no row int--beta--flow") {
		t.Errorf("rows that are missing: %v", errs)
	}
}

func mustLoad(t *testing.T, root string) map[string]Table {
	t.Helper()
	tb, err := Load(TablesDir(root, "go"))
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

// Writing the truth twice settles in the same state, removes the files of a fixture that is gone, and makes no tree.
func TestWriteTruth(t *testing.T) {
	root := t.TempDir()
	if err := WriteTruth(root, "go", map[string][]byte{"a.flow.jsonl": []byte("x")}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "codegen")); err == nil {
		t.Fatal("the tree was made")
	}
	if err := os.MkdirAll(Dir(root, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, files := range []map[string][]byte{{"a.flow.jsonl": []byte("x")}, {"a.flow.jsonl": []byte("x")}, {"b.calls.jsonl": nil}} {
		if err := WriteTruth(root, "go", files); err != nil {
			t.Fatal(err)
		}
	}
	if ents, _ := os.ReadDir(TruthDir(root, "go")); len(ents) != 1 || ents[0].Name() != "b.calls.jsonl" {
		t.Errorf("the files: %v", ents)
	}
}

func TestMeta(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "truth", "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "truth", "go", "_meta.json"), []byte(`{"toolchain":"go1.27.5","contexts":["x"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := Meta(root, "go")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m["toolchain"] != "go1.27.5" || m["contexts"] != nil || len(m["shapes"].(map[string]any)) != goShapes || len(m["keys"].([]any)) != 2 {
		t.Errorf("%s", b)
	}
}

// A real take of a Go fixture with a generated file: the rows have the position of the generated code, the call into the generated file is a
// row of the calls truth with a site in the hand-written one, and a second take is the same.
func TestTakeGo(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a fixture")
	}
	repo, _ := filepath.Abs("../..")
	root := t.TempDir()
	for _, n := range []string{"harness", "go.mod"} {
		if err := os.Symlink(filepath.Join(repo, n), filepath.Join(root, n)); err != nil {
			t.Fatal(err)
		}
	}
	writeTable(t, root, "go", "passthru", `{"shape":"passthru","variants":[
 {"name":"generate-func","decls":["type box{N} struct{ v {T} }"],
  "flow":["a := box{N}{v: {SRC}}","c := box{N}{v: {K}}","_, _ = a, c","{SINK}(copy{N}(a).v)"],"ctrl":["a := box{N}{v: {SRC}}","c := box{N}{v: {K}}","_, _ = a, c","{SINK}(copy{N}(c).v)"],
  "gen":[{"name":"fixture_gen.go","head":["// Code generated by gen; DO NOT EDIT.","package main"],"lines":["func copy{N}(b box{N}) box{N} {","\treturn box{N}{v: b.v}","}"]}],
  "mark":"func copy{N}(","mark_file":"fixture_gen.go"},{"name":"generate-method","n_a":"r"}]}`)
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	got, err := Take(root, "go", nil)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Take(root, "go", []string{"passthru--*"})
	if err != nil || truth.Same(got, again) != nil {
		t.Fatalf("a second take differs: %v", err)
	}
	flow, calls := string(got["passthru--generate-func.flow.jsonl"]), string(got["passthru--generate-func.calls.jsonl"])
	if n := strings.Count(flow, `"gen":"fixture_gen.go:`); n != 4 {
		t.Errorf("%d rows have a gen position:\n%s", n, flow)
	}
	if !strings.Contains(calls, `"callee":"fixture_gen.go:`) || !strings.Contains(calls, `"site":"fixture.go:`) {
		t.Errorf("the calls:\n%s", calls)
	}
	if err := os.MkdirAll(TruthDir(root, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteTruth(root, "go", got); err != nil {
		t.Fatal(err)
	}
	if errs := CheckTruth(root, "go"); len(errs) != 0 {
		t.Errorf("the taken truth does not check: %v", errs)
	}
}

// A mark with no slot is searched after the unit's own declaration, so that each type has its own gen position.
func TestGenPosMarkAfter(t *testing.T) {
	dir := t.TempDir()
	gen := "mixin _$CellIntMixin {\n  void f() {}\n}\n\nmixin _$CellStringMixin {\n  void f() {}\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "fixture.g.dart"), []byte(gen), 0o644); err != nil {
		t.Fatal(err)
	}
	v := Variant{Mark: "void f(", MarkFile: "fixture.g.dart", MarkAfter: "mixin _$Cell{N}Mixin {"}
	for typ, want := range map[string]string{"int": "fixture.g.dart:2:3", "string": "fixture.g.dart:6:3"} {
		s, _ := axes.SlotsOf("dart", typ)
		got, err := genPos(dir, "fixture.dart", nil, v, s, Unit{Type: typ})
		if err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", typ, got, err, want)
		}
	}
}

// Two types that have the same gen fail the take: the mark cannot tell their generated code apart.
func TestCheckDistinctGen(t *testing.T) {
	ok := []Row{{Type: "int", Gen: "fixture.go:3:1"}, {Type: "string", Gen: "fixture.go:9:1"}, {Type: "string", Gen: "fixture.go:9:1"}}
	if err := checkDistinctGen(ok); err != nil {
		t.Errorf("distinct gens: %v", err)
	}
	err := checkDistinctGen([]Row{{Type: "int", Gen: "fixture.go:3:1"}, {Type: "string", Gen: "fixture.go:3:1"}})
	if err == nil || !strings.Contains(err.Error(), "same gen") {
		t.Errorf("the same gen for two types: %v", err)
	}
}

// A pm/src that cannot be read (here a file in place of the directory) fails the take; one that is not there is fine and reaches the build.
func TestTakeFixtureReadsPmSrcErrors(t *testing.T) {
	root := t.TempDir()
	f := Fixture{ID: "passthru--x", Shape: "passthru"}
	dir := filepath.Join(Dir(root, "go"), "fixtures", f.ID)
	if err := os.MkdirAll(filepath.Join(dir, "pm"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, toolchains["go"].lang.File), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pm", "src"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := takeFixture(toolchains["go"], root, "go", f, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "pm/src") {
		t.Errorf("an unreadable pm/src: %v", err)
	}
}
