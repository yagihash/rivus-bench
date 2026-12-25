package coverage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// reachJSON has a field that reach.json no longer has, as the tree of an old release does: the table is built all the same.
const reachJSON = `{"scenarios":["s"],"uses":{"kinds":["IfStmt"]},"reach":[
{"scenario":"s","from":"r-a","to":"k-x","reached":true,"via":["l"],"ctxs":["call"]},
{"scenario":"s","from":"r-b","to":"k-x","reached":false,"reason":"sanitised"}]}`

func TestProgramsCells(t *testing.T) {
	root := t.TempDir()
	for _, l := range []string{"go", "dart"} {
		writeFile(t, root, "templates/"+l+"/programs/reqhandler/reach.json", reachJSON)
		writeFile(t, root, "programs/"+l+"/_meta.json", "{}")
	}
	writeFile(t, root, "templates/dart/programs/na.json", `{"reqhandler": "n/a: no such thing in Dart"}`)
	writeFile(t, root, "programs/go/reqhandler/program.json", "{}")
	writeFile(t, root, "programs/go/truth/reqhandler.flow.jsonl", `{"flow":true,"ctxs":["ref","call"]}`+"\n"+`{"flow":true,"ctxs":["call"]}`+"\n"+`{"flow":false,"reason":"sanitised"}`+"\n"+`{"flow":false,"reason":"sanitised"}`+"\n")
	writeFile(t, root, "programs/go/truth/reqhandler.calls.jsonl", "{}\n{}\n")
	sum, err := BuildSummary(root)
	if err != nil {
		t.Fatal(err)
	}
	g, d := sum.Programs["go"].Rows[0], sum.Programs["dart"].Rows[0]
	if g.ID != "go-prog-reqhandler" || g.State != "template" || g.Reached != 2 || g.Unreached["sanitised"] != 2 || g.CallsRows != 2 ||
		strings.Join(g.Sources, ",") != "r-a,r-b" || strings.Join(g.Sinks, ",") != "k-x" || strings.Join(g.Ctxs, ",") != "call,ref" {
		t.Errorf("go cell: %+v", g)
	}
	if d.State != "n/a" || d.Reason != "no such thing in Dart" {
		t.Errorf("dart cell: %+v", d)
	}
	if sum.Programs["rust"] != nil {
		t.Error("rust has no programs tree")
	}
	if errs := CheckProgramsNoTodo(root, "dart"); len(errs) != 0 {
		t.Errorf("dart: %v", errs)
	}
	os.Remove(filepath.Join(root, "programs/go/truth/reqhandler.flow.jsonl"))
	if errs := CheckProgramsNoTodo(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], "go-prog-reqhandler: state todo (no truth taken)") {
		t.Errorf("todo: %v", errs)
	}
	md := programsSection(progSummary(t, root))
	if !strings.Contains(md, "## Programs (G15)") || !strings.Contains(md, "`go-prog-reqhandler` | todo: no truth taken") {
		t.Errorf("section:\n%s", md)
	}
	js, err := RenderJSON(root)
	if err != nil || !strings.Contains(string(js), `"programs"`) {
		t.Errorf("json: %v", err)
	}
	page, err := HTML(progSummary(t, root))
	if err != nil || !strings.Contains(string(page), `id="go-prog-reqhandler"`) {
		t.Errorf("site: %v", err)
	}
}

// a language with 1 of 4 programs passes --no-todo; a template without truth still fails.
func TestProgramsNotBuilt(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "programs/go/_meta.json", "{}")
	for _, n := range []string{"a", "b", "c", "d"} {
		writeFile(t, root, "templates/dart/programs/"+n+"/reach.json", reachJSON)
	}
	writeFile(t, root, "templates/go/programs/a/reach.json", reachJSON)
	writeFile(t, root, "programs/go/a/program.json", "{}")
	writeFile(t, root, "programs/go/truth/a.flow.jsonl", `{"flow":true}`+"\n")
	sum := progSummary(t, root)
	rows := sum.Programs["go"].Rows
	if len(rows) != 4 || rows[0].State != "template" || rows[1].State != "not_built" || rows[3].State != "not_built" {
		t.Errorf("rows: %+v", rows)
	}
	if errs := CheckProgramsNoTodo(root, "go"); len(errs) != 0 {
		t.Errorf("1 of 4: %v", errs)
	}
	if md := programsSection(sum); !strings.Contains(md, "`go-prog-b` | not_built: no template in go") {
		t.Errorf("section:\n%s", md)
	}
	os.Remove(filepath.Join(root, "programs/go/truth/a.flow.jsonl"))
	if errs := CheckProgramsNoTodo(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], "go-prog-a: state todo") {
		t.Errorf("template without truth: %v", errs)
	}
}

// with no programs/ tree nothing of G15 is written.
func TestProgramsAbsent(t *testing.T) {
	sum := progSummary(t, "testdata")
	if sum.Programs != nil || programsSection(sum) != "" {
		t.Error("programs written without a tree")
	}
	js, _ := RenderJSON(filepath.Join("testdata"))
	if strings.Contains(string(js), `"programs"`) {
		t.Error("programs key without a tree")
	}
	page, err := HTML(sum)
	if err != nil || strings.Contains(string(page), "Programs (G15)") {
		t.Errorf("site: %v", err)
	}
}

func progSummary(t *testing.T, root string) Summary {
	sum, err := BuildSummary(root)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}
