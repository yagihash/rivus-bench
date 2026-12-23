package truth

// Helpers that the tests of more than one language, or a test with no language in its name, call. This file has no language in
// its name so that a change here runs every CI job (the path filters of .github/workflows/ci.yml).

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
)

// goFlowRoot makes a small repository in a temporary directory: the module, the runtime, one
// template row and its meaning entry (the Go tables have no entries yet; this is the test's).
func goFlowRoot(t *testing.T, meaning string) string {
	t.Helper()
	root := t.TempDir()
	put := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	copyFile := func(name string) {
		b, err := os.ReadFile(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		put(name, string(b))
	}
	copyFile("go.mod")
	for _, f := range []string{"rt.go", "calls.go", "flow.go"} {
		copyFile("harness/rt/go/" + f)
	}
	put("templates/go/ifstmt.tmpl", "package main\n\nimport rt \"github.com/yagihash/rivus-bench/harness/rt/go\"\n\nfunc fixture() {\n\trt.T(1)\n}\n")
	put("templates/go/rows/IfStmt.json", `[{"kind": "IfStmt", "variant": "-", "split": "hand", "source": "grammar", "state": "template", "reason": "", "template": "ifstmt.tmpl", "implicit_calls": [], "fresh_process": false}]`)
	put("templates/go/meaning/IfStmt.json", meaning)
	if errs := gen.Generate(root, "go"); len(errs) > 0 {
		t.Fatal(errs)
	}
	return root
}

const goFlowEntry = `[{"row": "IfStmt", "slots": ["A", "B", "U", "SINK"], "control": "U",
  "body": ["u := {U}", "x := {B}", "a := {A}", "if a > 0 {", "\tx = a", "}", "{SINK}(x)", "_ = u"],
  "flows": [{"id": "then", "from": "A", "to": "SINK", "via": "assign", "implicit": false}]}]`

// dartFlowRoot makes a small repository in a temporary directory: the runtime, one template
// row and its meaning entry, generated.
func dartFlowRoot(t *testing.T, meaning string) string {
	t.Helper()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	root := t.TempDir()
	put := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rtSrc, err := os.ReadFile("../rt/dart/lib/rt.dart")
	if err != nil {
		t.Fatal(err)
	}
	put("harness/rt/dart/lib/rt.dart", string(rtSrc))
	put("harness/rt/dart/pubspec.yaml", "name: rivus_bench_rt\nenvironment:\n  sdk: ^3.14.0\n")
	put("grammar/dart/pubspec.yaml", "environment:\n  sdk: ^3.14.0\n")
	put("templates/dart/ifstatement.tmpl", "import 'package:rivus_bench_rt/rt.dart';\n\nvoid fixture() {\n  {{probe \"fixture\"}}\n  t(1);\n}\n")
	put("templates/dart/rows/IfStatement.json", `[{"kind": "IfStatement", "variant": "-", "split": "hand", "source": "grammar", "state": "template", "reason": "", "template": "ifstatement.tmpl", "implicit_calls": [], "fresh_process": false}]`)
	put("templates/dart/meaning/IfStatement.json", meaning)
	if errs := gen.Generate(root, "dart"); len(errs) > 0 {
		t.Fatal(errs)
	}
	return root
}

// needCargo skips the test without cargo. When the environment variable CI is set, a skip would go unnoticed (CI runs
// without -v), so the test fails instead, as rustEnvOK of harness/scale does. It uses the toolchain called `stable`
// whatever rust-toolchain.toml says: the tests of the packages run at once (go test ./...), and rustup installing the
// pinned components in two of them at the same time fails. The toolchain a truth is taken with is the one in its
// _meta.json (TestTakeRustMatchesCommitted).
func needCargo(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("cargo"); err != nil {
		skip := t.Skipf
		if os.Getenv("CI") != "" {
			skip = t.Fatalf
		}
		skip("cargo is not on PATH: %v", err)
	}
	if os.Getenv("RUSTUP_TOOLCHAIN") == "" {
		t.Setenv("RUSTUP_TOOLCHAIN", "stable")
	}
	if os.Getenv("CARGO_HOME") == "" {
		t.Setenv("CARGO_HOME", t.TempDir())
	}
}

// rustTakeRoot generates the fixtures of a root built from the template.
func rustTakeRoot(t *testing.T, tmpl string) string { return rustTakeRootMeaning(t, tmpl, "") }

// rustTakeRootMeaning is rustTakeRoot with a meaning file for the kind K ("" for none).
func rustTakeRootMeaning(t *testing.T, tmpl, meaning string) string {
	t.Helper()
	needCargo(t)
	root := t.TempDir()
	put := func(name, content string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	row := func(variant string, fresh bool) string {
		f := "false"
		if fresh {
			f = "true"
		}
		return `{"kind":"K","variant":"` + variant + `","split":"hand","source":"grammar","state":"template","reason":"x","flow_reason":"todo","template":"k.tmpl","implicit_calls":[],"fresh_process":` + f + `}`
	}
	put("templates/rust/rows/K.json", "["+row("one", false)+","+row("two", true)+"]")
	put("templates/rust/k.tmpl", tmpl)
	if meaning != "" {
		put("templates/rust/meaning/K.json", meaning)
	}
	abs, err := filepath.Abs("../rt/rust")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "harness", "rt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(abs, filepath.Join(root, "harness", "rt", "rust")); err != nil {
		t.Fatal(err)
	}
	if errs := gen.Generate(root, "rust"); len(errs) > 0 {
		t.Fatal(errs)
	}
	return root
}

const rustStringTmpl = `use crate::rt::{d, p, t};

pub fn fixture() {
    {{probe "fixture"}}
    if d() {
        t(1);
    }
}
`
