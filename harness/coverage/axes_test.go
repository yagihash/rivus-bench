package coverage

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/codegen"
)

// A cell of the axes matrix is template with the count of its rows, n/a with the table's reason, or todo; a language with no axes/<lang>
// has no cells, and the JSON and COVERAGE.md say nothing of the set.
func TestAxesCells(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "axes/go/_meta.json", "{}")
	writeFile(t, root, "templates/go/axes/ctx.json", `{"axis":"ctx","variants":[
	  {"name":"local","flow":["{SRC}","{SINK}"],"ctrl":["{SRC}","{SINK}()"]},{"name":"call","n_a":"n/a: no such thing"}]}`)
	writeFile(t, root, "templates/go/axes/field.json", `{"axis":"field","variants":[
	  {"name":"local","flow":["{SRC}","{SINK}"],"ctrl":["{SRC}","{SINK}()"]}]}`)
	writeFile(t, root, "axes/go/truth/ctx--local.flow.jsonl", "{}\n{}\n{}\n{}\n")
	sum, err := BuildSummary(root)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]AxisRow{}
	for _, r := range sum.Axes["go"].Rows {
		by[r.ID] = r
	}
	want := 0
	for _, p := range axes.PlanFor("go") {
		want += len(p.Variants)
	}
	if len(by) != want {
		t.Errorf("%d cells, the plan has %d", len(by), want)
	}
	if r := by["go-axis-ctx--local"]; r.State != "template" || r.Rows != 4 || r.Axis != "ctx" || r.Variant != "local" {
		t.Errorf("template: %+v", r)
	}
	if r := by["go-axis-ctx--call"]; r.State != "n/a" || r.Reason != "no such thing" {
		t.Errorf("n/a: %+v", r)
	}
	if r := by["go-axis-field--local"]; r.State != "todo" || r.Reason != "no truth taken" {
		t.Errorf("no truth yet: %+v", r)
	}
	if r := by["go-axis-field--call"]; r.State != "todo" || !strings.Contains(r.Reason, "no template") {
		t.Errorf("no variant: %+v", r)
	}
	if md := axesSection(sum); !strings.Contains(md, "| `go-axis-ctx--local` | template | 4 |") {
		t.Errorf("markdown:\n%s", md)
	}
	if sum.Axes["dart"] != nil {
		t.Error("cells for a language with no axes tree")
	}
}

func TestAxesAbsent(t *testing.T) {
	sum := progSummary(t, "testdata")
	if sum.Axes != nil || axesSection(sum) != "" {
		t.Error("axes written without a tree")
	}
	js, _ := RenderJSON("testdata")
	if strings.Contains(string(js), `"axes"`) {
		t.Error("axes key without a tree")
	}
}

// --no-todo fails a todo axes cell and an n/a cell without a real reason, as for the programs cells.
func TestAxesNoTodo(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "axes/go/_meta.json", "{}")
	writeFile(t, root, "templates/go/axes/ctx.json", `{"axis":"ctx","variants":[
	  {"name":"local","flow":["{SRC}","{SINK}"],"ctrl":["{SRC}","{SINK}()"]},{"name":"call","n_a":"n/a: "}]}`)
	writeFile(t, root, "axes/go/truth/ctx--local.flow.jsonl", "{}\n")
	errs := strings.Join(CheckAxesNoTodo(root, "go"), "\n")
	if !strings.Contains(errs, "go-axis-ctx--call: n/a without a real reason") || !strings.Contains(errs, "go-axis-field--local: state todo") {
		t.Errorf("errors:\n%s", errs)
	}
	if strings.Contains(errs, "go-axis-ctx--local") {
		t.Errorf("a template cell failed:\n%s", errs)
	}
	if errs := CheckAxesNoTodo(root, "dart"); len(errs) != 0 {
		t.Errorf("dart has no axes tree: %v", errs)
	}
}

// A cell of the codegen matrix is template with the count of its rows, n/a with the table's reason, or todo; the plan has 66 cells in all.
func TestCodegenCells(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "codegen/rust/_meta.json", "{}")
	writeFile(t, root, "templates/rust/codegen/passthru.json", `{"shape":"passthru","variants":[
	  {"name":"macro-rules","flow":["{SRC}","{SINK}"],"ctrl":["{SRC}","{SINK}()"],"mark":"x!("}]}`)
	writeFile(t, root, "templates/rust/codegen/call.json", `{"shape":"call","variants":[
	  {"name":"macro-rules","flow":["{SRC}","{SINK}"],"ctrl":["{SRC}","{SINK}()"],"mark":"x!("},{"name":"macro-collapse","n_a":"n/a: no such thing"}]}`)
	writeFile(t, root, "codegen/rust/truth/passthru--macro-rules.flow.jsonl", "{}\n{}\n{}\n{}\n")
	writeFile(t, root, "codegen/dart/_meta.json", "{}")
	writeFile(t, root, "codegen/go/_meta.json", "{}")
	sum, err := BuildSummary(root)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]CodegenRow{}
	n := 0
	for _, l := range []string{"rust", "dart", "go"} {
		for _, r := range sum.Codegen[l].Rows {
			by[r.ID] = r
			n++
		}
	}
	want := 0
	for _, l := range []string{"rust", "dart", "go"} {
		for _, ps := range codegen.PlanFor(l) {
			want += len(ps.Mechanisms) // one cell for each (shape, mechanism) of the plan
		}
	}
	if n != want || len(by) != want {
		t.Errorf("%d cells (%d ids), the plan has %d", n, len(by), want)
	}
	if r := by["rust-codegen-passthru--macro-rules"]; r.State != "template" || r.Rows != 4 || r.Shape != "passthru" || r.Mechanism != "macro-rules" {
		t.Errorf("template: %+v", r)
	}
	if r := by["rust-codegen-call--macro-collapse"]; r.State != "n/a" || r.Reason != "no such thing" {
		t.Errorf("n/a: %+v", r)
	}
	if r := by["rust-codegen-accessor--macro-rules"]; r.State != "todo" || !strings.Contains(r.Reason, "no template") {
		t.Errorf("no variant: %+v", r)
	}
	if md := codegenSection(sum); !strings.Contains(md, "| `rust-codegen-passthru--macro-rules` | template | 4 |") {
		t.Errorf("markdown:\n%s", md)
	}
	if errs := CheckCodegenNoTodo(root, "rust"); len(errs) == 0 {
		t.Error("todo cells pass --no-todo")
	}
}

func TestCodegenAbsent(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "axes/go/_meta.json", "{}")
	sum, err := BuildSummary(root)
	if err != nil || sum.Codegen != nil || strings.Contains(codegenSection(sum), "Codegen") {
		t.Errorf("a tree with no codegen has cells: %v %+v", err, sum.Codegen)
	}
}
