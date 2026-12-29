package combos

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

const rustTestMeaning = `[{"row": "assert", "slots": ["A", "U", "SINK"], "control": "U",
 "body": ["let x = {A};", "{SINK}(x);"],
 "flows": [{"id": "e1", "from": "A", "to": "SINK", "via": "assign", "implicit": false}]}]`

// rustTestRoot makes a root with the real call, file and pkg templates, a one-row meaning table and the given extra files
// (path -> content); harness/gen's driver is linked from the repository.
func rustTestRoot(t *testing.T, meaning string, files map[string]string) string {
	t.Helper()
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	write := func(p, s string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []string{"call", "file", "pkg"} {
		b, err := os.ReadFile(filepath.Join(abs, "templates", "rust", "combos", c+".tmpl"))
		if err != nil {
			t.Fatal(err)
		}
		write("templates/rust/combos/"+c+".tmpl", string(b))
	}
	write("templates/rust/meaning/assert.json", meaning)
	write("combos/rust/reps.json", `{"assert": {"E": "e1", "C": "ctrl-1"}}`)
	if err := os.MkdirAll(filepath.Join(root, "harness"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(abs, "harness", "gen"), filepath.Join(root, "harness", "gen")); err != nil {
		t.Fatal(err)
	}
	for p, s := range files {
		write(p, s)
	}
	return root
}

func readFx(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "combos", "rust", "fixtures", "assert", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRustFixtureFiles(t *testing.T) {
	root := rustTestRoot(t, rustTestMeaning, nil)
	if err := GenerateRustFixtures(root); err != nil {
		t.Fatal(err)
	}
	combo := readFx(t, root, "combo.json")
	// the hop of the call context is the call `ctx_call_e(ctx_s)` of the e variant, its callee the definition of ctx_call_e
	for _, want := range []string{`"func": "flow_e1_call"`, `"ctx": "call"`, `"edge": "arg-param"`, `"site": "fixture.rs:`, `"callee": "fixture.rs:`, ` ctx_call_e"`} {
		if !strings.Contains(combo, want) {
			t.Errorf("combo.json lacks %s:\n%s", want, combo)
		}
	}
	// file: the callee is in carrier.rs, a module of fixture.rs; pkg: the callee is in ext/src/lib.rs, the crate ext
	for _, want := range []string{`"callee": "carrier.rs:`, `"callee": "ext/src/lib.rs:`} {
		if !strings.Contains(combo, want) {
			t.Errorf("combo.json lacks %s:\n%s", want, combo)
		}
	}
	if fx := readFx(t, root, "fixture.rs"); !strings.Contains(fx, "mod carrier_file;") {
		t.Errorf("fixture.rs does not declare the module of carrier.rs:\n%s", fx)
	}
	if !strings.Contains(readFx(t, root, "carrier.rs"), "pub fn ctx_file_e(") {
		t.Error("carrier.rs lacks the callee")
	}
	if !strings.Contains(readFx(t, root, "ext/src/lib.rs"), "pub fn ctx_pkg_e(") {
		t.Error("ext/src/lib.rs lacks the callee")
	}
	if !strings.Contains(readFx(t, root, "ext/Cargo.toml"), `name = "ext"`) {
		t.Error("ext/Cargo.toml is not written")
	}
	if c := readFx(t, root, "Cargo.toml"); !strings.Contains(c, `ext = { path = "ext" }`) || !strings.Contains(c, "rivus-bench-rt") {
		t.Errorf("Cargo.toml has no ext dependency:\n%s", c)
	}
	// the manifest depends on the runtime crate, so the driver takes the runtime from it
	if m := readFx(t, root, "main.rs"); !strings.Contains(m, "\npub use rivus_bench_rt::rt;\n") || strings.Contains(m, "mod rt;") {
		t.Errorf("main.rs does not take the runtime from the crate:\n%s", m)
	}
}

// Without a crate of its own the manifest has no runtime crate, and the driver keeps the runtime as a module.
func TestRustDriverWithoutCrate(t *testing.T) {
	root := rustTestRoot(t, rustTestMeaning, map[string]string{"templates/rust/combos/na.json": `{"assert@pkg": "r"}`})
	if err := GenerateRustFixtures(root); err != nil {
		t.Fatal(err)
	}
	if c := readFx(t, root, "Cargo.toml"); strings.Contains(c, "rivus-bench-rt") {
		t.Fatalf("Cargo.toml depends on the runtime crate:\n%s", c)
	}
	if m := readFx(t, root, "main.rs"); !strings.Contains(m, "\nmod rt;\n") || strings.Contains(m, "rivus_bench_rt") {
		t.Errorf("main.rs does not have the runtime as a module:\n%s", m)
	}
}

func TestRustNATodoSkip(t *testing.T) {
	// a cell of na.json and one of todo.json are not written; the contexts left are
	root := rustTestRoot(t, rustTestMeaning, map[string]string{
		"templates/rust/combos/na.json":   `{"assert@file": "n/a: test"}`,
		"templates/rust/combos/todo.json": `{"assert@pkg": "todo: test"}`,
	})
	if err := GenerateRustFixtures(root); err != nil {
		t.Fatal(err)
	}
	combo := readFx(t, root, "combo.json")
	if !strings.Contains(combo, `"ctx": "call"`) || strings.Contains(combo, `"ctx": "file"`) || strings.Contains(combo, `"ctx": "pkg"`) {
		t.Errorf("the cells of na and todo are not skipped:\n%s", combo)
	}
	if _, err := os.Stat(filepath.Join(root, "combos", "rust", "fixtures", "assert", "ext")); err == nil {
		t.Error("ext is written though the pkg cell is skipped")
	}
	// a fixture of todo.json has no directory; one whose cells are all skipped has none either
	root = rustTestRoot(t, rustTestMeaning, map[string]string{"templates/rust/combos/todo.json": `{"assert": "todo: test"}`})
	if err := GenerateRustFixtures(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "combos", "rust", "fixtures", "assert")); err == nil {
		t.Error("a todo fixture is written")
	}
}

func TestRustReadErrors(t *testing.T) {
	// a todo.json that is not JSON is an error, and so is one that cannot be read (a directory)
	for name, f := range map[string]func(root string){
		"parse": func(root string) {
			must(t, os.WriteFile(filepath.Join(root, "templates/rust/combos/todo.json"), []byte("{"), 0o644))
		},
		"read": func(root string) {
			must(t, os.Remove(filepath.Join(root, "templates/rust/combos/na.json")))
			must(t, os.Mkdir(filepath.Join(root, "templates/rust/combos/na.json"), 0o755))
		},
	} {
		root := rustTestRoot(t, rustTestMeaning, map[string]string{"templates/rust/combos/todo.json": "{}", "templates/rust/combos/na.json": "{}"})
		f(root)
		if err := GenerateRustFixtures(root); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestRustBodyErrors(t *testing.T) {
	for name, tc := range map[string]struct{ body, want string }{
		"two sinks": {`["let x = {A};", "{SINK}(x);", "{SINK}(x);"]`, "two sink calls"},
		"assigns":   {`["let x = {A};", "ctx_src = 1;", "{SINK}(x);"]`, "assigns to the parameter"},
		"no sink":   {`["let x = {A};"]`, "no sink call"},
	} {
		meaning := strings.Replace(rustTestMeaning, `"body": ["let x = {A};", "{SINK}(x);"]`, `"body": `+tc.body, 1)
		root := rustTestRoot(t, meaning, nil)
		err := GenerateRustFixtures(root)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, tc.want)
		}
	}
}

// A string variant of a Rust fixture: String constants, the string source and sink, and the elem load by a pattern.
func TestRustFillString(t *testing.T) {
	m := table.Meaning{Row: "k#v", Slots: []string{"A", "B", "SINK"}, IntSlots: []string{}}
	got := rustFill(m, "let x: {TYPE} = {A}; let y = {B}; {SINK}(x); let z: {TYPE} = {ZERO};", "f", "A", RustParam, table.TypeString, table.TypeString)
	want := `let x: String = ctx_src; let y = "c20".to_string(); sink_string(x); let z: String = String::new();`
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
	if rustElemLet(table.TypeString) != "let [ctx_src] = " || rustElemIdx(table.TypeInt) != "[0]" {
		t.Error("elem load")
	}
}

// TestArgRustDirContexts: the argument direction lists the contexts that combos/rust/_meta.json lists.
func TestArgRustDirContexts(t *testing.T) {
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "combos", "rust", "_meta.json"))
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Contexts []string `json:"contexts"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		t.Fatal(err)
	}
	d, err := argRustDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.ctxs, meta.Contexts) {
		t.Fatalf("argRustDir contexts %v, _meta.json %v", d.ctxs, meta.Contexts)
	}
}

// The shared declarations take the int type when the fixture has an int variant, whatever the first control is.
func TestSharedDeclType(t *testing.T) {
	s := repVariant{role: "C", src: table.TypeString, val: table.TypeString, sink: table.TypeString}
	i := repVariant{role: "E", src: table.TypeInt, val: table.TypeInt, sink: table.TypeInt}
	if got, err := sharedDeclType([]repVariant{s, i}); err != nil || got.value != table.TypeInt {
		t.Errorf("mixed: got %v, %v", got, err)
	}
	if got, err := sharedDeclType([]repVariant{s}); err != nil || got.value != table.TypeString {
		t.Errorf("string only: got %v, %v", got, err)
	}
	s2 := s
	s2.sink = table.TypeInt
	if _, err := sharedDeclType([]repVariant{s, s2}); err == nil {
		t.Error("disagreeing variants: want an error")
	}
	if _, err := sharedDeclType(nil); err == nil {
		t.Error("no variant: want an error")
	}
}

func TestRenameProbeFileOnlyTouchesProbes(t *testing.T) {
	src := "// see fixture.rs:3 for it\nlet s = \"fixture.rs:9\";\nlet _a = p(\"fixture.rs:12:8 fmt\");\n"
	want := "// see fixture.rs:3 for it\nlet s = \"fixture.rs:9\";\nlet _a = p(\"ext/src/lib.rs:12:8 fmt\");\n"
	if got := string(RenameProbeFile([]byte(src), "ext/src/lib.rs")); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRustProfileDevStopsAtNextSection(t *testing.T) {
	got := rustProfileDev()
	if !strings.HasPrefix(got, "[profile.dev]") || strings.Contains(got[1:], "\n[") {
		t.Errorf("profile.dev section: %q", got)
	}
	m := "[package]\nname = \"x\"\n\n[profile.dev]\nopt-level = 0\n\n[profile.release]\nlto = true\n"
	if g := cutSection(m, "[profile.dev]"); g != "[profile.dev]\nopt-level = 0\n\n" {
		t.Errorf("a section after profile.dev: %q", g)
	}
}
