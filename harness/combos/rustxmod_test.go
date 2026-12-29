package combos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const xmodTestMeaning = `[{"row": "assert", "slots": ["A", "U", "SINK"], "control": "U",
 "body": ["let x = {A};", "{SINK}(x);"],
 "flows": [{"id": "e1", "from": "A", "to": "SINK", "via": "assign", "implicit": false},
           {"id": "i1", "from": "A", "to": "SINK", "via": "assign", "implicit": true}]}]`

const xmodTestTmpl = `pub fn {FUNC}() {
    @@PROBE {FUNC}|{FUNC}@@
    let ctx_s = {SOURCE}();
    <<hop:arg-param=c>>xmod_lib::ctx_xmod_{k}(ctx_s);
}
<<file:lib/src/lib.rs>>
pub fn <<def:c=ctx_xmod_{k}>>ctx_xmod_{k}({PARAM}: {TYPE}) {
    @@PROBE ctx_xmod_{k}|ctx_xmod_{k}@@
    {BODY}
}
`

func xmodTestRoot(t *testing.T, reps string, files map[string]string) string {
	t.Helper()
	f := map[string]string{
		"templates/rust/combos/xmod/xmod.tmpl": xmodTestTmpl,
		"combos/rust/reps.json":                reps,
	}
	for k, v := range files {
		f[k] = v
	}
	return rustTestRoot(t, xmodTestMeaning, f)
}

func readXmod(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "combos", "rust", "xmod", "fixtures", "assert", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestRustXmodLayout: a fixture is a workspace of app and lib; the I representative has no variant; every path of combo.json begins with
// app/ or lib/; the callee is in the lib crate, which the app depends on through the workspace.
func TestRustXmodLayout(t *testing.T) {
	root := xmodTestRoot(t, `{"assert": {"E": "e1", "I": "i1", "C": "ctrl-1"}}`, nil)
	if err := GenerateRustXmod(root); err != nil {
		t.Fatal(err)
	}
	combo := readXmod(t, root, "combo.json")
	for _, want := range []string{`"func": "flow_e1_xmod"`, `"func": "ctrl_1_xmod"`, `"ctx": "xmod"`, `"edge": "arg-param"`, `"site": "app/fixture.rs:`, `"callee": "lib/src/lib.rs:`, `"sink": "lib/src/lib.rs:`} {
		if !strings.Contains(combo, want) {
			t.Errorf("combo.json lacks %s:\n%s", want, combo)
		}
	}
	if strings.Contains(combo, "i1") || strings.Contains(combo, `"site": "fixture.rs`) {
		t.Errorf("combo.json has an I variant or an unprefixed path:\n%s", combo)
	}
	for name, wants := range map[string][]string{
		"Cargo.toml":     {"[workspace]", `members = ["app", "lib"]`, "[workspace.dependencies]", `xmod_lib = { path = "lib" }`, "rivus-bench-rt = { path ="},
		"app/Cargo.toml": {`name = "assert"`, "xmod_lib = { workspace = true }", "rivus-bench-rt = { workspace = true }"},
		"lib/Cargo.toml": {`name = "xmod_lib"`, "rivus-bench-rt = { workspace = true }"},
		"app/fixture.rs": {`p("app/fixture.rs:`, "xmod_lib::ctx_xmod_e(ctx_s);"},
		"lib/src/lib.rs": {`p("lib/src/lib.rs:`, "pub fn ctx_xmod_e(", "use rivus_bench_rt::rt::"},
		"app/main.rs":    {"\npub use rivus_bench_rt::rt;\n"},
	} {
		got := readXmod(t, root, name)
		for _, w := range wants {
			if !strings.Contains(got, w) {
				t.Errorf("%s lacks %q:\n%s", name, w, got)
			}
		}
	}
	if m := readXmod(t, root, "app/main.rs"); strings.Contains(m, "mod rt;") {
		t.Errorf("app/main.rs has the runtime a second time, as a module:\n%s", m)
	}
	for _, gone := range []string{"fixture.rs", "main.rs", "ext"} {
		if _, err := os.Stat(filepath.Join(root, "combos", "rust", "xmod", "fixtures", "assert", gone)); err == nil {
			t.Errorf("%s is at the fixture's root: the files are in app/ and lib/", gone)
		}
	}
}

// TestRustXmodTodo: a fixture with no E representative needs its todo cell, and with it nothing is written; a pkg cell that is n/a or
// todo is the same for xmod.
func TestRustXmodTodo(t *testing.T) {
	iOnly := `{"assert": {"I": "i1", "C": "ctrl-1"}}`
	if err := GenerateRustXmod(xmodTestRoot(t, iOnly, nil)); err == nil || !strings.Contains(err.Error(), "no E representative") {
		t.Errorf("an I-only fixture with no todo cell: got %v", err)
	}
	for name, f := range map[string]map[string]string{
		"xmod todo": {"templates/rust/combos/xmod/todo.json": `{"assert@xmod": "` + xmodTodo + `"}`},
		"pkg n/a":   {"templates/rust/combos/na.json": `{"assert@pkg": "n/a: test"}`},
		"pkg todo":  {"templates/rust/combos/todo.json": `{"assert@pkg": "todo: test"}`},
	} {
		root := xmodTestRoot(t, `{"assert": {"E": "e1", "C": "ctrl-1"}}`, f)
		if name == "xmod todo" {
			root = xmodTestRoot(t, iOnly, f)
		}
		if err := GenerateRustXmod(root); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := os.Stat(filepath.Join(root, "combos", "rust", "xmod", "fixtures", "assert")); err == nil {
			t.Errorf("%s: the fixture is written", name)
		}
	}
}

// TestRustXmodNoTemplate: without templates/rust/combos/xmod nothing is written, and the base set is as it was.
func TestRustXmodNoTemplate(t *testing.T) {
	root := rustTestRoot(t, rustTestMeaning, nil)
	if err := GenerateRustFixtures(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "combos", "rust", "xmod")); err == nil {
		t.Error("combos/rust/xmod is written with no template")
	}
}
