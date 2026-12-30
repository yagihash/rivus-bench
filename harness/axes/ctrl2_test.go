package axes

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ctrl2Table is ctxTable with a second control, which gives the sink a constant.
var ctrl2Table = strings.Replace(ctxTable, `"{SINK}(b.v)"]},`, `"{SINK}(b.v)"],
  "ctrl2":["a := req{N}{v: {SRC}}","b := req{N}{v: {K}}","_, _ = a, b","{SINK}({K2})"]},`, 1)

func TestGenerateSecondControl(t *testing.T) {
	table := `{"axis":"ctx","variants":[{"name":"local","flow":["x := {SRC}","{SINK}(x)"],"ctrl":["x := {SRC}","{SINK}({K})"],"ctrl2":["x := {SRC}","{SINK}({K2})"]},{"name":"call","n_a":"r"}]}`
	for _, c := range []struct{ lang, file, driver string }{
		{"go", "fixture.go", "main.go"}, {"dart", "fixture.dart", "main.dart"}, {"rust", "fixture.rs", "main.rs"},
	} {
		root := t.TempDir()
		writeTable(t, root, c.lang, "ctx", table)
		files, errs := Generate(root, c.lang)
		if len(errs) > 0 {
			t.Fatal(c.lang, errs)
		}
		dir := "axes/" + c.lang + "/fixtures/ctx--local/"
		fx := string(files[dir+c.file])
		for _, typ := range Types {
			var at []int
			for _, fn := range []string{"flow_" + typ, "ctrl_" + typ, "ctrl2_" + typ} {
				at = append(at, strings.Index(fx, " "+fn+"() {"))
			}
			if slices.Contains(at, -1) || !slices.IsSorted(at) {
				t.Errorf("%s %s: the functions are at %v:\n%s", c.lang, typ, at, fx)
			}
			// The driver of Go and Dart runs the list in the fixture file; Rust's names each function.
			list := fx
			if c.lang == "rust" {
				list = string(files[dir+c.driver])
			}
			entry := map[string]string{"go": `"ctrl2_` + typ + `": ctrl2_` + typ, "dart": "'ctrl2_" + typ + "': ctrl2_" + typ, "rust": `("ctrl2_` + typ + `", &fixture::ctrl2_` + typ + `)`}[c.lang]
			if !strings.Contains(list, entry) {
				t.Errorf("%s: the list of variants lacks %q:\n%s", c.lang, entry, list)
			}
		}
		if c.lang == "rust" && !strings.Contains(string(files[dir+c.driver]), "[(&str, &dyn Fn()); 6]") {
			t.Errorf("rust: not six variants:\n%s", files[dir+c.driver])
		}
	}
}

func TestValidateSecondControl(t *testing.T) {
	flow := []string{"x := {SRC}", "y := {K}", "{SINK}(x)"}
	ctrl := []string{"x := {SRC}", "y := {K}", "{SINK}(y)"}
	for _, c := range []struct {
		name  string
		ctrl2 []string
		want  string
	}{
		{"fine", []string{"x := {SRC}", "y := {K}", "{SINK}({K2})"}, ""},
		{"two lines differ", []string{"x := {K}", "y := {SRC}", "{SINK}(x)"}, "ctrl2 differs from flow in 2 lines"},
		{"equal to ctrl", ctrl, "ctrl2 is equal to ctrl"},
		{"no source", []string{"x := {K2}", "y := {K}", "{SINK}(x)"}, "ctrl2 has 0 of {SRC}"},
		{"no sink", []string{"x := {SRC}", "y := {K}", "_ = x"}, "ctrl2 has 0 of {SINK}"},
		{"another length", []string{"x := {SRC}", "{SINK}(x)"}, "ctrl2 has 2 lines"},
		{"unknown slot", []string{"x := {SRC}", "y := {K}", "{SINK}({X})"}, "the slot {X}"},
	} {
		got := strings.Join(validateVariant("go", "ctx", Variant{Name: "local", Flow: flow, Ctrl: ctrl, Ctrl2: c.ctrl2}), "\n")
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
	}
	if errs := validateVariant("go", "ctx", Variant{Name: "local", NA: "r", Ctrl2: ctrl}); len(errs) != 1 {
		t.Errorf("n_a with a ctrl2: %v", errs)
	}
}

// A ctrl2 key that is present and empty is refused, in a variant with lines and in an n_a one; a variant without the key is not.
func TestValidateEmptySecondControl(t *testing.T) {
	const lines = `"flow":["x := {SRC}","{SINK}(x)"],"ctrl":["x := {SRC}","{SINK}({K})"]`
	for _, c := range []struct {
		name, variant string
		refused       bool
	}{
		{"no key", lines, false},
		{"empty list", lines + `,"ctrl2":[]`, true},
		{"null", lines + `,"ctrl2":null`, true},
		{"no key, n_a", `"n_a":"r"`, false},
		{"empty list, n_a", `"n_a":"r","ctrl2":[]`, true},
		{"null, n_a", `"n_a":"r","ctrl2":null`, true},
	} {
		root := t.TempDir()
		writeTable(t, root, "go", "ctx", `{"axis":"ctx","variants":[{"name":"local",`+c.variant+`},{"name":"call","n_a":"r"}]}`)
		tables, err := Load(filepath.Join(root, "templates", "go", "axes"))
		if err != nil {
			t.Fatal(c.name, err)
		}
		got := Validate("go", tables)
		if !c.refused && len(got) != 0 {
			t.Errorf("%s: %v", c.name, got)
		}
		if c.refused && (len(got) != 1 || !strings.HasPrefix(got[0], "ctx--local: ctrl2 is empty")) {
			t.Errorf("%s: not refused by name: %v", c.name, got)
		}
	}
}

// The take of a table with a second control gives three rows for each type, holds the second control to the check of a control, and the
// check of the tree wants its row.
func TestTakeSecondControl(t *testing.T) {
	root := tempModule(t)
	writeTable(t, root, "go", "ctx", ctrl2Table)
	take := func() (map[string][]byte, error) {
		files, errs := Generate(root, "go")
		if len(errs) > 0 {
			t.Fatal(errs)
		}
		if err := Write(root, "go", files); err != nil {
			t.Fatal(err)
		}
		return Take(root, "go", nil)
	}
	files, err := take()
	if err != nil {
		t.Fatal(err)
	}
	flow := string(files["ctx--local.flow.jsonl"])
	if n := strings.Count(flow, "\n"); n != 6 {
		t.Fatalf("%d rows, not 6:\n%s", n, flow)
	}
	for _, typ := range Types {
		if !strings.Contains(flow, `"id":"`+typ+`--ctrl2"`) {
			t.Errorf("no row %s--ctrl2:\n%s", typ, flow)
		}
	}
	if err := WriteTruth(root, "go", files); err != nil {
		t.Fatal(err)
	}
	if errs := CheckTruth(root, "go"); len(errs) > 0 {
		t.Fatal(errs)
	}

	// A table that no longer names the second control: the tree still has its function, and its rows have no function in the table.
	writeTable(t, root, "go", "ctx", ctxTable)
	if errs := CheckTruth(root, "go"); len(errs) == 0 {
		t.Error("a ctrl2 function that the table does not name passes")
	}
	gen, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if err := Write(root, "go", gen); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(CheckTruth(root, "go"), "\n"); !strings.Contains(got, "int--ctrl2 has the fixture, axis, variant, pair or id of another") {
		t.Errorf("a row of a ctrl2 that the table does not name: %q", got)
	}
	// And the other way: the table has it, the truth lacks its row.
	writeTable(t, root, "go", "ctx", ctrl2Table)
	var rows []string
	for _, l := range strings.SplitAfter(flow, "\n") {
		if !strings.Contains(l, `"id":"int--ctrl2"`) {
			rows = append(rows, l)
		}
	}
	files["ctx--local.flow.jsonl"] = []byte(strings.Join(rows, ""))
	if err := WriteTruth(root, "go", files); err != nil {
		t.Fatal(err)
	}
	gen, _ = Generate(root, "go")
	if err := Write(root, "go", gen); err != nil {
		t.Fatal(err)
	}
	if got := CheckTruth(root, "go"); len(got) != 1 || !strings.Contains(got[0], "no row int--ctrl2") {
		t.Errorf("a missing row: %v", got)
	}

	// A second control whose sink changes with the source.
	writeTable(t, root, "go", "ctx", strings.Replace(ctrl2Table, `"{SINK}({K2})"]},`, `"{SINK}(a.v + b.v)"]},`, 1))
	if _, err := take(); err == nil || !strings.Contains(err.Error(), "ctrl2_int is a control but the sink's value changes") {
		t.Errorf("a leaking second control: %v", err)
	}
}

// tempModule is a root for Take that builds its Go fixtures against the runtime of this repository.
func tempModule(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	mod := "module example.test/axes\n\ngo 1.27\n\nrequire github.com/yagihash/rivus-bench v0.0.0\n\nreplace github.com/yagihash/rivus-bench => " + abs + "\n"
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}
