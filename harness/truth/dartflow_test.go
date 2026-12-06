package truth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
)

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

const dartStringEntry = `[{"row": "IfStatement", "slots": ["A", "B", "U", "SINK"], "control": "U",
  "body": ["var u = {U};", "var x = {B};", "var a = {A};", "if (d()) {", "  x = a;", "}", "{SINK}(x);", "u.toString();"],
  "flows": [{"id": "then", "from": "A", "to": "SINK", "via": "assign", "implicit": false, "type": "string"}]}]`

// The Dart driver runs a string variant, and the shared run check judges its string sink (§4.3).
func TestDartStringFlowCheck(t *testing.T) {
	files, err := Take(dartFlowRoot(t, dartStringEntry), DartLang)
	if err != nil {
		t.Fatal(err)
	}
	got := string(files["ifstatement.flow.jsonl"])
	for _, w := range []string{`"func":"ctrl_1"`, `"func":"flow_then"`, `"flow":true`, `"type":"string"`} {
		if !strings.Contains(got, w) {
			t.Errorf("flow lines lack %s:\n%s", w, got)
		}
	}
}

// A string variant whose sink is fed a constant fails the take, and so does a control whose sink changes.
func TestDartStringFlowCheckFails(t *testing.T) {
	bad := strings.Replace(dartStringEntry, `"{SINK}(x);"`, `"{SINK}('k');", "x.toString();"`, 1)
	_, err := Take(dartFlowRoot(t, bad), DartLang)
	if err == nil || !strings.Contains(err.Error(), "flow_then is a flow but the sink's value never changes") {
		t.Errorf("want the constant string sink reported, got %v", err)
	}
	leaky := strings.Replace(dartStringEntry, `"{SINK}(x);"`, `"x = u;", "{SINK}(x);"`, 1)
	_, err = Take(dartFlowRoot(t, leaky), DartLang)
	if err == nil || !strings.Contains(err.Error(), "ctrl_1 is a control but the sink's value changes") {
		t.Errorf("want the leaking control reported, got %v", err)
	}
}
