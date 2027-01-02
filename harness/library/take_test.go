package library

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/truth"
)

// written is a temporary root with the generated trees of the ctor--main cell of the table.
func written(t *testing.T, table string) string {
	t.Helper()
	plan(t, Cell{"ctor", Main})
	root := tempRoot(t, table)
	if err := Write(root, "go", generate(t, root)); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(root, "truth", "go", "_meta.json"), []byte(`{"contexts":{},"lang":"go","toolchain":"go1"}`))
	return root
}

// The take of a good table gives the six rows, twice the same; the tree with that truth passes the check, and one with another does not.
func TestTakeCtorMain(t *testing.T) {
	root := written(t, ctorTable)
	files, err := Take(root, "go", nil)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Take(root, "go", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := truth.Same(files, again); err != nil {
		t.Fatal(err)
	}
	got := string(files["ctor--main.flow.jsonl"])
	if len(files) != 1 || strings.Count(got, "\n") != 6 {
		t.Fatalf("files %v:\n%s", files, got)
	}
	for _, want := range []string{
		`{"fixture":"ctor--main","flow":true,"func":"RunFlowInt","id":"int--flow","implicit":false,"sink":"gate/gate.go:`,
		`"flow":false,"func":"RunCtrlString","id":"string--ctrl",`,
		`"flow":false,"func":"RunCtrl2Int","id":"int--ctrl2",`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	// a take that is limited to other fixtures keeps the committed files
	for range 2 {
		if err := WriteTruth(root, "go", files); err != nil {
			t.Fatal(err)
		}
	}
	kept, err := Take(root, "go", []string{"field--*"})
	if err != nil || !maps.EqualFunc(files, kept, func(a, b []byte) bool { return string(a) == string(b) }) {
		t.Fatalf("with -only: %v %v", kept, err)
	}

	meta, err := Meta(root, "go")
	if err != nil || !strings.Contains(string(meta), `"fixtures":["ctor--main"]`) || strings.Contains(string(meta), "contexts") {
		t.Fatalf("meta %s %v", meta, err)
	}
	check := func(want string) {
		t.Helper()
		errs := strings.Join(CheckTruth(root, "go"), "\n")
		if want == "" && errs != "" || !strings.Contains(errs, want) {
			t.Errorf("errors %q, want %q", errs, want)
		}
	}
	check("_meta.json: is not there")
	put(t, MetaPath(root, "go"), meta)
	check("")
	flow := filepath.Join(TruthDir(root, "go"), "ctor--main.flow.jsonl")
	put(t, flow, []byte(strings.Replace(got, `"flow":true`, `"flow":false`, 1)))
	check("take the truth again")
	put(t, flow, []byte(got))
	put(t, filepath.Join(TruthDir(root, "go"), "gone--main.flow.jsonl"), nil)
	check("is not the file of a fixture")
	if err := WriteTruth(root, "go", files); err != nil { // removes it
		t.Fatal(err)
	}
	check("")
	extra := filepath.Join(Dir(root, "go"), "fixtures", "ctor--main", "more.go")
	put(t, extra, []byte("package main\n"))
	check("no table makes this file")
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(Dir(root, "go"), "fixtures", "ctor--main", "go.mod"), []byte("module examplelib\n"))
	check("is not what `harness gen-library` writes")
}

// Each check of the take fails on a table that is wrong in that way.
func TestTakeErrors(t *testing.T) {
	const off, on = `"off": ["gate.Run{F}(gate.New{F}(false))"]`, `"on": ["gate.Run{F}(gate.New{F}(true))"]`
	for _, c := range []struct{ name, old, new, want string }{
		{"a flow that the main leaves off", on, `"on": ["gate.Run{F}(gate.New{F}(false))"]`,
			"flowInt is a flow but the sink's value never changes"},
		{"a ctrl that the main turns on", off, `"off": ["gate.Run{F}(gate.New{F}(true))"]`,
			"ctrlInt is a control but its run reaches a sink"},
		{"a ctrl2 whose library does not ignore the setting", `"return &Opts{F}{raw: false}"]`, `"return &Opts{F}{raw: true}"]`,
			"ctrl2Int is a control but its run reaches a sink"},
		{"a ctrl2 whose emit is never entered", `["return &Opts{F}{raw: raw}", "return &Opts{F}{raw: false}"]`, `["emit{F}(s, o)", "_, _ = s, o"]`,
			"ctrl2Int never enters the library's emitCtrl2Int"},
		{"a unit that the main never enters", off, `"off": ["_ = gate.New{F}(false)"]`,
			"ctrlInt never enters the library's RunCtrlInt"},
	} {
		t.Run(c.name, func(t *testing.T) {
			table := strings.Replace(ctorTable, c.old, c.new, 1)
			if table == ctorTable {
				t.Fatalf("%q is not in the table", c.old)
			}
			_, err := Take(written(t, table), "go", nil)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %v, want one with %q", err, c.want)
			}
		})
	}
}

// A given main whose func main does not call a unit's function fails the take: what the main does not do does not decide a row.
func TestTakeUncalledUnit(t *testing.T) {
	root := written(t, ctorTable)
	path := filepath.Join(Dir(root, "go"), "fixtures", "ctor--main", "start", "main.go")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(src), "\tctrlInt()\n", "", 1)
	if changed == string(src) {
		t.Fatalf("no call of ctrlInt in\n%s", src)
	}
	put(t, path, []byte(changed))
	if _, err := Take(root, "go", nil); err == nil || !strings.Contains(err.Error(), "main never calls ctrlInt") {
		t.Errorf("error %v", err)
	}
}

// A given main that reaches emit<F> by another function than Run<F> fails the take: the row's source, which is in Run<F>, never ran.
func TestTakeRunNeverEntered(t *testing.T) {
	table := strings.NewReplacer(
		`"func emit{F}(s {T}, o *Opts{F}) {",`,
		`"func Also{F}(o *Opts{F}) {", "\ts := {SRC}", "\temit{F}(s, o)", "}", "", "func emit{F}(s {T}, o *Opts{F}) {",`,
		"gate.Run{F}(", "gate.Also{F}(",
	).Replace(ctorTable)
	_, err := Take(written(t, table), "go", nil)
	if want := "flowInt never enters the library's RunFlowInt"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error %v, want one with %q", err, want)
	}
}
