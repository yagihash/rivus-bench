package truth

import (
	"os"
	"path/filepath"
	"strings"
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

// The Go driver runs the variants with each source value, and the shared run check
// (flowcheck.go) judges them; the flow lines come from the table.
func TestGoFlowCheck(t *testing.T) {
	files, err := Take(goFlowRoot(t, goFlowEntry), GoLang)
	if err != nil {
		t.Fatal(err)
	}
	got := string(files["ifstmt.flow.jsonl"])
	for _, w := range []string{`"func":"ctrl_1"`, `"func":"flow_then"`, `"flow":true`, `"sink":"fixture.go:`} {
		if !strings.Contains(got, w) {
			t.Errorf("flow lines lack %s:\n%s", w, got)
		}
	}
}

// A table whose flow is not observable (the slot's value is never what the sink sees) fails the check.
func TestGoFlowCheckFails(t *testing.T) {
	bad := strings.Replace(goFlowEntry, `"{SINK}(x)"`, `"{SINK}(0 * x)"`, 1)
	_, err := Take(goFlowRoot(t, bad), GoLang)
	if err == nil || !strings.Contains(err.Error(), "flow_then is a flow but the sink's value never changes") {
		t.Errorf("want the unobservable flow reported, got %v", err)
	}
}
