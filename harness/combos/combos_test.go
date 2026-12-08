package combos

import (
	"github.com/yagihash/rivus-bench/harness/gen"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const repoRoot = "../.."

func TestCounts(t *testing.T) {
	want := map[string][2]int{"go": {191, 166}, "dart": {276, 214}, "rust": {266, 237}}
	for lang, w := range want {
		reps, err := Reps(lang, repoRoot)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, r := range reps {
			if r.E != "" {
				n++
			}
			if r.I != "" {
				n++
			}
		}
		if n != w[0] || len(reps) != w[1] {
			t.Errorf("%s: %d representatives and %d fixtures, want %d and %d", lang, n, len(reps), w[0], w[1])
		}
		if errs := Check(repoRoot, lang); len(errs) > 0 {
			t.Errorf("%s: %v", lang, errs)
		}
	}
}

func TestContexts(t *testing.T) {
	for lang, na := range map[string]int{"go": 0, "dart": 1, "rust": 0} {
		n := 0
		for _, c := range Contexts(lang) {
			if c.NA != "" {
				n++
			}
		}
		if len(Contexts(lang)) != 9 || n != na {
			t.Errorf("%s: %d contexts, %d n/a", lang, len(Contexts(lang)), n)
		}
	}
}

// miniRoot makes a small root with one row's meaning and truth.
func miniRoot(t *testing.T, flows, truth string) string {
	root := t.TempDir()
	dir := filepath.Join(root, "templates", "go", "meaning")
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.MkdirAll(filepath.Join(root, "truth", "go"), 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "IfStmt.json"), []byte(`[{"row":"IfStmt#basic","slots":["A","SINK","C"],"control":"C","body":["x"],"flows":[`+flows+`]}]`), 0o644))
	must(t, os.WriteFile(filepath.Join(root, "truth", "go", "ifstmt--basic.flow.jsonl"), []byte(truth), 0o644))
	return root
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fl(id string) string {
	return `{"id":"` + id + `","from":"A","to":"SINK","via":"assign"}`
}

func row(id, typ string, flow bool) string {
	b := "false"
	if flow {
		b = "true"
	}
	return `{"id":"` + id + `","flow":` + b + `,"implicit":false,"type":"` + typ + `"}` + "\n"
}

func TestStability(t *testing.T) {
	root := miniRoot(t, fl("a"), row("a", "int", true)+row("ctrl-1", "int", false))
	must(t, Write(root, "go"))
	first, _ := Read(root, "go")
	if first["ifstmt--basic"].E != "a" {
		t.Fatalf("%v", first)
	}
	// a flow added before the recorded one in the table does not change the entry
	root2 := miniRoot(t, fl("z")+","+fl("a"), row("a", "int", true)+row("z", "int", true)+row("ctrl-1", "int", false))
	must(t, os.MkdirAll(filepath.Join(root2, "combos", "go"), 0o755))
	data, _ := os.ReadFile(Path(root, "go"))
	must(t, os.WriteFile(Path(root2, "go"), data, 0o644))
	must(t, Write(root2, "go"))
	got, _ := Read(root2, "go")
	if got["ifstmt--basic"] != first["ifstmt--basic"] {
		t.Errorf("entry changed: %v", got)
	}
	if errs := Check(root2, "go"); len(errs) > 0 {
		t.Error(errs)
	}
}

func TestNoIntControl(t *testing.T) {
	root := miniRoot(t, fl("a"), row("a", "int", true)+row("ctrl-1", "string", false))
	if _, err := Reps("go", root); err == nil {
		t.Error("a row without an int control must be an error")
	}
}

func TestCheckFindsProblems(t *testing.T) {
	root := miniRoot(t, fl("a"), row("a", "int", true)+row("ctrl-1", "int", false))
	if errs := Check(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], "no entry") {
		t.Errorf("missing entry: %v", errs)
	}
	must(t, os.MkdirAll(filepath.Join(root, "combos", "go"), 0o755))
	must(t, os.WriteFile(Path(root, "go"), []byte(`{"ifstmt--basic":{"E":"nope","C":"ctrl-1"}}`), 0o644))
	if errs := Check(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], "not an int flow") {
		t.Errorf("bad id: %v", errs)
	}
}

func TestNotImportedByTruth(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "github.com/yagihash/rivus-bench/harness/truth").Output()
	if err != nil {
		t.Skip("go list:", err)
	}
	if strings.Contains(string(out), "harness/combos") {
		t.Error("harness/truth imports harness/combos: the Rust shared input hash would change")
	}
}

func TestTemplate(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "templates", "go", "combos")
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "call.tmpl"), []byte("func ctxCall(src {TYPE}) {<<hop:arg-param>>\n\t{BODY}\n}\nctxCall(s<<hop:arg-param>>)\n"), 0o644))
	tm, err := LoadTemplate(root, "go", "call")
	must(t, err)
	if len(tm.Hops) != 2 || tm.Hops[0].Line != 1 || tm.Hops[0].Col != 27 || tm.Hops[1].Line != 4 {
		t.Errorf("%+v", tm.Hops)
	}
	got := tm.Render("int", "src", []string{"src++", "sink(src)"}, "src := src")
	if want := "func ctxCall(src int) {\n\tsrc := src\n\tsrc++\n\tsink(src)\n}\nctxCall(s)\n"; got != want {
		t.Errorf("got %q", got)
	}
	if !Assigns([]string{"src++"}, "src") || Assigns([]string{"sink(src)", "x.src = 1", "a == src"}, "src") {
		t.Error("Assigns")
	}
}

func TestPlace(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "templates", "go", "combos")
	must(t, os.MkdirAll(dir, 0o755))
	tmpl := "func <<def:c=ctx{K}>>ctx{K}(p {TYPE}) {\n\t{BODY}\n}\n\nfunc {FUNC}() {\n\t<<hop:arg-param=c>>ctx{K}(s)\n}\n"
	must(t, os.WriteFile(filepath.Join(dir, "call.tmpl"), []byte(tmpl), 0o644))
	tm, err := LoadTemplate(root, "go", "call")
	must(t, err)
	p, err := tm.Place(map[string]string{"TYPE": "int", "K": "E", "FUNC": "f"}, []string{"a", "sink(a)"}, "")
	must(t, err)
	if want := "func ctxE(p int) {\n\ta\n\tsink(a)\n}\n\nfunc f() {\n\tctxE(s)\n}\n"; strings.Join(p.Lines, "\n") != want {
		t.Errorf("lines %q", strings.Join(p.Lines, "\n"))
	}
	d := p.CalleeAt["c"]
	if d.Line != 1 || d.Col != 6 || d.Callee != "ctxE" || p.BodyLine != 1 {
		t.Errorf("callee %+v body %d", d, p.BodyLine)
	}
	// the hop is on line 7 of the result: the body added one line
	if len(p.Hops) != 1 || p.Hops[0].Line != 7 || p.Hops[0].Col != 2 || p.Hops[0].Callee != "c" {
		t.Errorf("hops %+v", p.Hops)
	}
}

func TestStdImports(t *testing.T) {
	got, err := stdImports("func f() {\n\t_ = fmt.Sprint(1)\n\t_ = sort.Ints\n\tx := struct{ time int }{}\n\t_ = x.time\n}\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "fmt" || got[1] != "sort" {
		t.Errorf("%v", got)
	}
}

func TestStdImportsError(t *testing.T) {
	if _, err := stdImports("func f( {\n"); err == nil || !strings.Contains(err.Error(), "standard imports") {
		t.Errorf("err %v", err)
	}
}

func TestPatchDriver(t *testing.T) {
	got, err := patchDriver([]byte("x\n\trt.RunFlows(nil, ss)\n"), false)
	if err != nil || !strings.Contains(string(got), "rt.RunFlows(flowVariants, ss)") {
		t.Errorf("%s %v", got, err)
	}
	if _, err := patchDriver([]byte("rt.RunFlows(m, ss)"), false); err == nil {
		t.Error("a driver without the call must fail")
	}
}

func TestPkgImports(t *testing.T) {
	got, err := pkgImports("go", "x", []string{"b/b.go", "a/a.go", "a/a2.go", "m.go"})
	if err != nil || got != "\ta \"github.com/yagihash/rivus-bench/combos/go/fixtures/x/a\"\n\tb \"github.com/yagihash/rivus-bench/combos/go/fixtures/x/b\"\n" {
		t.Errorf("%q %v", got, err)
	}
	if _, err := pkgImports("go", "x", []string{"a/p/p.go", "b/p/p.go"}); err == nil {
		t.Error("two subpackages of one name must fail")
	}
}

func TestExtraProbePath(t *testing.T) {
	got, perrs := gen.InsertProbesIn("dep/dep.go", []byte("package dep\n\nfunc F() {\n}\n"))
	if len(perrs) > 0 || !strings.Contains(string(got), `rt.P("dep/dep.go:`) || strings.Contains(string(got), `"fixture.go:`) {
		t.Errorf("%s %v", got, perrs)
	}
}

func TestMergeFailsLikeCheck(t *testing.T) {
	root := miniRoot(t, fl("a"), row("a", "int", true)+row("ctrl-1", "int", false))
	must(t, Write(root, "go"))
	// the row stays but loses its positive int flow
	must(t, os.WriteFile(filepath.Join(root, "truth", "go", "ifstmt--basic.flow.jsonl"), []byte(row("a", "int", false)+row("ctrl-1", "int", false)), 0o644))
	err := Write(root, "go")
	if err == nil {
		t.Fatal("Write must fail for an entry whose row has no positive int flow")
	}
	errs := Check(root, "go")
	if !strings.Contains(strings.Join(errs, "\n"), err.Error()) {
		t.Errorf("Merge %q is not one of Check's %q", err, errs)
	}
}
