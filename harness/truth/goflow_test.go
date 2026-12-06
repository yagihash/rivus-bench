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

const goStringEntry = `[{"row": "IfStmt", "slots": ["A", "B", "U", "SINK"], "control": "U",
  "body": ["u := {U}", "x := {B}", "a := {A}", "if rt.D() {", "\tx = a", "}", "{SINK}(x)", "_ = u"],
  "flows": [{"id": "then", "from": "A", "to": "SINK", "via": "assign", "implicit": false, "type": "string"}]}]`

// A string variant is generated with sourceString/sinkString, run, and written with type "string" (§4.3).
func TestGoStringFlowCheck(t *testing.T) {
	files, err := Take(goFlowRoot(t, goStringEntry), GoLang)
	if err != nil {
		t.Fatal(err)
	}
	got := string(files["ifstmt.flow.jsonl"])
	for _, w := range []string{`"func":"ctrl_1"`, `"func":"flow_then"`, `"flow":true`, `"type":"string"`} {
		if !strings.Contains(got, w) {
			t.Errorf("flow lines lack %s:\n%s", w, got)
		}
	}
	if strings.Contains(got, `"type":"int"`) {
		t.Errorf("no int line expected:\n%s", got)
	}
}

// A string variant whose sink is fed a constant fails the take, and so does a control whose sink changes.
func TestGoStringFlowCheckFails(t *testing.T) {
	bad := strings.Replace(goStringEntry, `"{SINK}(x)"`, `"{SINK}(\"k\")", "_ = x"`, 1)
	_, err := Take(goFlowRoot(t, bad), GoLang)
	if err == nil || !strings.Contains(err.Error(), "flow_then is a flow but the sink's value never changes") {
		t.Errorf("want the constant string sink reported, got %v", err)
	}
	leaky := strings.Replace(goStringEntry, `"{SINK}(x)"`, `"x = u", "{SINK}(x)"`, 1)
	_, err = Take(goFlowRoot(t, leaky), GoLang)
	if err == nil || !strings.Contains(err.Error(), "ctrl_1 is a control but the sink's value changes") {
		t.Errorf("want the leaking control reported, got %v", err)
	}
}

// {TYPE} and {ZERO}, an int selector slot (int_slots) and a string source with an int sink (sink_type) (§4.3).
const goSelectorEntry = `[{"row": "IfStmt", "slots": ["A", "B", "S", "U", "SINK"], "control": "U", "int_slots": ["S"],
  "body": ["var z {TYPE} = {ZERO}", "x := {A}", "y := {B}", "u := {U}", "_ = u", "if {S} >= 0 {", "\tx = y", "}", "x += z", "{SINK}(x)"],
  "flows": [
    {"id": "then", "from": "B", "to": "SINK", "via": "assign", "implicit": false, "type": "string"},
    {"id": "sel", "from": "S", "to": "SINK", "via": "control", "implicit": true, "type": "int", "sink_type": "string"}]}]`

const goCompareEntry = `[{"row": "IfStmt", "slots": ["A", "U", "SINK"], "control": "U",
  "body": ["a := {A}", "u := {U}", "_ = u", "r := 0", "if len(a) > 5 {", "\tr = 1", "}", "{SINK}(r)"],
  "flows": [{"id": "len", "from": "A", "to": "SINK", "via": "compare", "implicit": true, "type": "string", "sink_type": "int"}]}]`

func TestGoStringSelectorAndSinkType(t *testing.T) {
	files, err := Take(goFlowRoot(t, goSelectorEntry), GoLang)
	if err != nil {
		t.Fatal(err)
	}
	got := string(files["ifstmt.flow.jsonl"])
	if !strings.Contains(got, `"id":"sel"`) || !strings.Contains(got, `"sink_type":"string"`) || !strings.Contains(got, `"type":"int"`) || strings.Count(got, `"sink_type"`) != 1 {
		t.Errorf("the selector flow is int with a string sink, written once:\n%s", got)
	}
	files, err = Take(goFlowRoot(t, goCompareEntry), GoLang)
	if err != nil {
		t.Fatal(err)
	}
	got = string(files["ifstmt.flow.jsonl"])
	if strings.Count(got, `"sink_type":"int"`) != 2 || strings.Count(got, `"type":"string"`) != 2 { // the flow and the control
		t.Errorf("a string source with an int sink:\n%s", got)
	}
	// the int sink does not change with the string source: the flow fails
	bad := strings.Replace(goCompareEntry, `len(a) > 5`, `len(a) > 0`, 1)
	if _, err := Take(goFlowRoot(t, bad), GoLang); err == nil || !strings.Contains(err.Error(), "flow_len is a flow but the sink's value never changes") {
		t.Errorf("want the unchanging int sink reported, got %v", err)
	}
}
