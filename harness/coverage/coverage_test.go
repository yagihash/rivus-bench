package coverage

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/grammar/rust/lexical"
	"github.com/yagihash/rivus-bench/harness/combos"
	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/testtool"
)

func TestGolden(t *testing.T) {
	got, err := Render("testdata")
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.WriteFile("testdata/COVERAGE.golden.md", got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("testdata/COVERAGE.golden.md")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("COVERAGE.md differs from the golden file:\n%s", got)
	}
	again, err := Render("testdata")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, again) {
		t.Error("output is not deterministic")
	}
}

func TestSummaryGolden(t *testing.T) {
	dir := t.TempDir()
	if err := WriteDir("testdata", dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dir + "/coverage.json")
	if err != nil {
		t.Fatal(err)
	}
	if md, _ := os.ReadFile(dir + "/COVERAGE.md"); !bytes.Equal(md, mustRender(t)) {
		t.Error("COVERAGE.md written by WriteDir differs from Render")
	}
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.WriteFile("testdata/coverage.golden.json", got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("testdata/coverage.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("coverage.json differs from the golden file:\n%s", got)
	}
}

func mustRender(t *testing.T) []byte {
	t.Helper()
	b, err := Render("testdata")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A kind no rule matches is "other"; only kinds that are none of the categories may be there.
func TestKindCategoryOther(t *testing.T) {
	allowed := map[string]bool{"Comment": true, "CommentGroup": true, "CommentReference": true, "Directive": true, "Object": true}
	for lang := range categoryRules {
		rows, err := table.LoadDir(filepath.Join("..", "..", "templates", lang, "rows"))
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if r.Source == "grammar" && KindCategory(lang, r.Kind) == "other" && !allowed[r.Kind] {
				t.Errorf("%s %s has no category", lang, r.Kind)
			}
		}
	}
}

// Rules are tried in order: pin kinds a broader rule (prefix "Switch", prefix "Constructor", suffix "Reference") could shadow.
func TestKindCategoryPinned(t *testing.T) {
	for _, c := range []struct{ lang, kind, cat string }{
		{"dart", "SwitchExpression", "expressions"}, {"dart", "SwitchExpressionCase", "expressions"},
		{"dart", "SwitchStatement", "statements"}, {"dart", "ConstructorReference", "expressions"},
		{"dart", "ConstructorDeclaration", "declarations"}, {"dart", "CommentReference", "other"},
		{"rust", "expressions/if-expr.IfExpression", "expressions"}, {"rust", "items/functions.Function", "items"},
		{"rust", "tokens.INTEGER_LITERAL", "lexical"}, {"rust", "trait-bounds.TypeParamBounds", "types"},
		{"rust", "procedural-macros.ProcMacro", "macros"}, {"go", "CaseClause", "statements"}, {"go", "BinaryExpr", "expressions"},
	} {
		if got := KindCategory(c.lang, c.kind); got != c.cat {
			t.Errorf("%s %s: %s, want %s", c.lang, c.kind, got, c.cat)
		}
	}
}

// A row with neither a meaning entry nor a reason fails the coverage build.
func TestFlowReasonRequired(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "templates", "go", "rows")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	row := `[{"kind": "BasicLit", "variant": "-", "split": "hand", "source": "grammar", "state": "template", "reason": "", "template": "t.tmpl", "implicit_calls": [], "fresh_process": false}]`
	if err := os.WriteFile(filepath.Join(dir, "BasicLit.json"), []byte(row), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Render(root); err == nil || !strings.Contains(err.Error(), "BasicLit: no meaning entry and no flow_reason") {
		t.Errorf("Render: %v", err)
	}
	if _, err := RenderJSON(root); err == nil {
		t.Error("RenderJSON accepted a row without a flow truth reason")
	}
}

// Every kind of a lexical chapter gets the lexical category, whatever the chapter list holds.
func TestLexicalCategory(t *testing.T) {
	for _, c := range lexical.Chapters {
		if got := KindCategory("rust", c+".Anything"); got != "lexical" {
			t.Errorf("%s: %s, want lexical", c, got)
		}
	}
}

// The committed Rust tables: every template or trap row has a meaning entry or a flow_reason (Render fails otherwise), and
// the Rust section shows the flow column, with the proving entry among the rows (it is not the only one) that have flow truth.
func TestCommittedRustFlowColumn(t *testing.T) {
	got, err := Render("../..")
	if err != nil {
		t.Fatal(err)
	}
	_, rust, ok := strings.Cut(string(got), "\n## Rust\n")
	if !ok {
		t.Fatal("no Rust section")
	}
	if !strings.Contains(rust, "| flow truth |") || !strings.Contains(rust, "assignmentexpression--value | 1 | 5 | 0 | yes (1 file, 2 flows); string: yes (1 flows) |") {
		t.Error("the Rust flow column or the proving entry is missing")
	}
}

func TestStringState(t *testing.T) {
	for name, tc := range map[string]struct {
		row  table.Row
		fi   flowInfo
		want string
	}{
		"string flow": {table.Row{}, flowInfo{Flows: 3, String: 1}, "yes"},
		"int-only":    {table.Row{StringReason: "int-only"}, flowInfo{Flows: 2}, "int-only"},
		"neither":     {table.Row{}, flowInfo{Flows: 2}, "todo"},
	} {
		if got := StringState(tc.row, tc.fi); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
	var c FlowCounts
	c.add("", "yes")
	c.add("", "int-only")
	c.add("", "todo")
	c.add("no-value", "")
	if got, want := c.line(), "Flow truth: 3 rows with, 1 without (no-value 1). String: 1 yes, 1 int-only, 1 todo.\n\n"; got != want {
		t.Errorf("line %q, want %q", got, want)
	}
}

func TestStringFlowsAgreesWithTable(t *testing.T) {
	for _, lang := range []string{"go", "dart", "rust"} {
		ms, err := table.LoadMeaningDir(filepath.Join("..", "..", "templates", lang, "meaning"))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range ms {
			if (stringFlows(m) > 0) != table.HasStringFlow(m) {
				t.Errorf("%s %s: stringFlows %d, HasStringFlow %v", lang, m.Row, stringFlows(m), table.HasStringFlow(m))
			}
		}
	}
}

func TestStringWord(t *testing.T) {
	for in, want := range map[string]string{"yes": "yes", "todo": "todo", "int-only": "no: int-only"} {
		if got := stringWord(in); got != want {
			t.Errorf("stringWord(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCombosCells(t *testing.T) {
	sum, err := BuildSummary("testdata")
	if err != nil {
		t.Fatal(err)
	}
	cl := sum.Combos["go"]
	if cl == nil || sum.Combos["rust"] == nil {
		t.Fatalf("combos = %+v", sum.Combos)
	}
	got := map[string]ComboRow{}
	for _, r := range cl.Rows {
		got[r.ID] = r
	}
	// a cell of a base row with `arch` (its combos fixture has `asm!(`) carries the arch; a Go cell does not
	for _, r := range sum.Combos["rust"].Rows {
		if r.Ctx == "call" && (r.Fixture != "inline-assembly-regoperand" || r.State != "template" || r.Arch != "x86_64") {
			t.Errorf("asm cell = %+v", r)
		}
		if r.Ctx != "call" && r.State == "template" && r.Arch != "x86_64" {
			t.Errorf("asm cell without arch = %+v", r)
		}
	}
	for _, r := range cl.Rows {
		if r.Arch != "" {
			t.Errorf("a Go cell has arch: %+v", r)
		}
	}
	if r := got["go-ifstmt--if@call"]; r.State != "template" || r.FlowRows != 2 || r.CallsRows != 1 || r.Reps != 3 {
		t.Errorf("call cell = %+v", r)
	}
	if r := got["go-ifstmt--if@closure"]; r.State != "template" || r.FlowRows != 1 || r.CallsRows != 0 {
		t.Errorf("closure cell = %+v", r)
	}
	if r := got["go-basiclit@call"]; r.State != "todo" || r.Reps != 2 {
		t.Errorf("todo cell = %+v", r)
	}
	if r := got["go-ifstmt--if@pkg"]; r.State != "n/a" || r.FlowRows != 0 {
		t.Errorf("n/a cell of a fixture with truth = %+v", r)
	}
	if r := got["go-basiclit@pkg"]; r.State != "n/a" || r.Reason != "the fixture has no second package" {
		t.Errorf("n/a cell = %+v", r)
	}
	if c := cl.Counts; c.BaseRows != 2 || c.Cells != 20 || c.Template != 8 || c.NA != 4 || c.Todo != 8 || c.Reps != 5 || c.FlowRows != 3 || c.CallsRows != 1 {
		t.Errorf("counts = %+v", c)
	}
	if page, err := HTML(sum); err != nil || !strings.Contains(string(page), `id="go-ifstmt--if@call"`) {
		t.Errorf("site has no combos cell: %v", err)
	}
}

func TestCombosRetCells(t *testing.T) {
	sum, err := BuildSummary("testdata")
	if err != nil {
		t.Fatal(err)
	}
	cl := sum.CombosRet["go"]
	if cl == nil || sum.CombosRet["rust"] == nil {
		t.Fatalf("combos_ret = %+v", sum.CombosRet)
	}
	got := map[string]ComboRow{}
	for _, r := range cl.Rows {
		got[r.ID] = r
	}
	if r := got["go-ifstmt--if@call:ret"]; r.State != "template" || r.FlowRows != 1 || r.CallsRows != 1 {
		t.Errorf("call cell = %+v", r)
	}
	if r := got["go-ifstmt--if@iface:ret"]; r.State != "template" || r.FlowRows != 0 {
		t.Errorf("iface cell = %+v", r)
	}
	if r := got["go-ifstmt--if@pkg:ret"]; r.State != "n/a" || r.Reason != "the fixture has no second package" {
		t.Errorf("inherited n/a cell = %+v", r)
	}
	if r := got["go-basiclit@call:ret"]; r.State != "n/a" || r.Reason != "the sink is in a nested item" {
		t.Errorf("form X cell = %+v", r)
	}
	// the Rust return cell of an asm fixture carries the arch of its base row, as the base matrix does
	for _, r := range sum.CombosRet["rust"].Rows {
		if r.Arch != "x86_64" {
			t.Errorf("Rust return cell without arch = %+v", r)
		}
	}
	if c := cl.Counts; c.Template != 8 || c.Todo != 0 || c.NA != 12 || c.Cells != 20 {
		t.Errorf("counts = %+v", c)
	}
	// with no return template, no context is in the return matrix: all are listed as not built, none is todo
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "combos", "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile("testdata/combos/go/reps.json")
	if err := os.WriteFile(filepath.Join(tmp, "combos", "go", "reps.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	empty, err := buildComboRet(tmp, "go", map[string][2]string{"basiclit": {"BasicLit", "-"}, "ifstmt--if": {"IfStmt", "if"}})
	if err != nil || empty.Counts.Todo != 0 || empty.Counts.Cells != 2 || empty.Counts.NA != 2 || len(empty.Rows) != 2 || len(empty.NotBuilt) != 9 {
		t.Errorf("no return tree: %v %+v %v", err, empty.Counts, empty.NotBuilt)
	}
	for _, r := range sum.Combos["go"].Rows {
		if strings.Contains(r.ID, ":ret") {
			t.Errorf("G13 matrix has a return cell %s", r.ID)
		}
	}
}

// A context with a fixture and truth but no return template is not built: it is out of the matrix and listed.
func TestCombosRetNotBuilt(t *testing.T) {
	tmp := t.TempDir()
	if err := copyTree("testdata", tmp); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(tmp, "templates", "go", "combos", "ret", "iface.tmpl")); err != nil {
		t.Fatal(err)
	}
	fp := filepath.Join(tmp, "combos", "go", "return", "truth", "ifstmt--if.flow.jsonl")
	data, err := os.ReadFile(fp)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fp, append(data, []byte(`{"id":"x--iface--ret","combo":"go-ifstmt--if@iface:ret","ctx":"iface","dir":"ret"}`+"\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	// the committed truth of the context is still there: the build fails and names the language and context
	_, err = BuildSummary(tmp)
	if err == nil || !strings.Contains(err.Error(), `combos/go/return holds truth for context "iface"`) {
		t.Fatalf("a return context with truth and no template: %v", err)
	}
	files, err := filepath.Glob(filepath.Join(tmp, "combos", "go", "return", "truth", "*.jsonl"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no return truth files: %v", err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var keep []string
		for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			if l != "" && !strings.Contains(l, `"ctx":"iface"`) {
				keep = append(keep, l)
			}
		}
		if err := os.WriteFile(f, []byte(strings.Join(keep, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sum, err := BuildSummary(tmp)
	if err != nil {
		t.Fatal(err)
	}
	cl := sum.CombosRet["go"]
	if len(cl.NotBuilt) != 1 || cl.NotBuilt[0] != "iface" || len(cl.Contexts) != 9 || cl.Counts.Cells != 18 || cl.Counts.Todo != 0 {
		t.Errorf("not built = %v, contexts %v, counts %+v", cl.NotBuilt, cl.Contexts, cl.Counts)
	}
	for _, r := range cl.Rows {
		if r.Ctx == "iface" {
			t.Errorf("cell %s of a context with no template", r.ID)
		}
	}
	if !strings.Contains(combosRetSection(sum), "- Go: iface\n") {
		t.Error("COVERAGE.md does not name the context that is not built")
	}
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
}

// harness/truth is the input of the Rust shared hash: it must not reach the coverage or the combos code.
func TestOutsideTruthDeps(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "github.com/yagihash/rivus-bench/harness/truth").Output()
	if err != nil {
		testtool.Unavailable(t, "go list: %v", err)
	}
	for _, p := range strings.Fields(string(out)) {
		if strings.HasSuffix(p, "/harness/coverage") || strings.HasSuffix(p, "/harness/combos") {
			t.Errorf("harness/truth depends on %s", p)
		}
	}
}

func TestCountRowsUntagged(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.flow.jsonl")
	if err := os.WriteFile(p, []byte("{\"ctx\":\"call\"}\n{\"id\":\"a\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := countRows(p, "call"); err == nil {
		t.Fatal("a truth row without ctx was counted")
	}
}

// G17: the xmod matrix exists only with a combos/<lang>/xmod tree; its cells are template (rows of the ctx), n/a (the pkg cell's, or
// xmod/na.json), or todo with the reason of xmod/todo.json; the G13 and return matrices do not get the contexts.
func TestCombosXmodMatrix(t *testing.T) {
	tmp := t.TempDir()
	if err := copyTree("testdata", tmp); err != nil {
		t.Fatal(err)
	}
	sum, err := BuildSummary(tmp)
	if err != nil || sum.CombosXmod != nil {
		t.Fatalf("no xmod tree: %v %+v", err, sum.CombosXmod)
	}
	for _, c := range append(append([]string{}, sum.Combos["go"].Contexts...), sum.CombosRet["go"].Contexts...) {
		if c == "xmod" || c == "xwork" {
			t.Errorf("context %s is in the G13 or return matrix", c)
		}
	}
	w := func(rel, s string) {
		p := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("combos/go/fixtures/basiclit/fixture.go", "package x\n") // the pkg cell has its fixture and truth, so the cells below are not todo by it
	w("combos/go/truth/basiclit.flow.jsonl", "")
	w("templates/go/combos/na.json", `{"ifstmt--if@pkg":"n/a: the fixture has no second package"}`)
	w("combos/go/xmod/truth/basiclit.flow.jsonl", `{"id":"x--xmod","combo":"go-basiclit@xmod","ctx":"xmod"}`+"\n")
	w("templates/go/combos/xmod/todo.json", `{"xwork":"G17 covers E reps only"}`)
	if sum, err = BuildSummary(tmp); err != nil {
		t.Fatal(err)
	}
	got := map[string]ComboRow{}
	for _, r := range sum.CombosXmod["go"].Rows {
		got[r.ID] = r
	}
	if r := got["go-basiclit@xmod"]; r.State != "template" || r.FlowRows != 1 {
		t.Errorf("xmod cell = %+v", r)
	}
	if r := got["go-basiclit@xwork"]; r.State != "todo" || r.Reason != "G17 covers E reps only" {
		t.Errorf("xwork cell = %+v", r)
	}
	if r := got["go-ifstmt--if@xmod"]; r.State != "n/a" || r.Reason != "the fixture has no second package" {
		t.Errorf("a cell whose pkg cell is n/a = %+v", r)
	}
	if c := sum.CombosXmod["go"].Counts; c.Cells != 4 || c.Template != 1 || c.NA != 2 || c.Todo != 1 {
		t.Errorf("counts = %+v", c)
	}
	if sum.CombosXmod["rust"] != nil || !strings.Contains(combosXmodSection(sum), "### Go") {
		t.Error("only Go has the tree; the section names it")
	}
	for _, e := range CheckCombosNoTodo(tmp, "go") {
		if strings.Contains(e, "@xmod") || strings.Contains(e, "@xwork") {
			t.Errorf("a todo xmod cell is no failure of --no-todo: %v", e)
		}
	}
}

// G17: xmod does not widen the representatives. In the committed tree a fixture's xmod cell is n/a with the reason of its pkg cell, and
// a fixture whose pkg cell is todo is not a template in xmod; every other xmod cell is a template (the same fixtures as `pkg`).
func TestXmodCellsAgreeWithPkg(t *testing.T) {
	sum, err := BuildSummary("../..")
	if err != nil {
		t.Fatal(err)
	}
	for lang, x := range sum.CombosXmod {
		pkg := map[string]ComboRow{}
		for _, r := range sum.Combos[lang].Rows {
			if r.Ctx == "pkg" {
				pkg[r.Fixture] = r
			}
		}
		n := 0
		for _, r := range x.Rows {
			if r.Ctx != "xmod" {
				continue
			}
			n++
			p, ok := pkg[r.Fixture]
			if !ok {
				t.Errorf("%s: %s has no pkg cell", lang, r.ID)
			} else if p.State == "n/a" && (r.State != "n/a" || r.Reason != p.Reason) {
				t.Errorf("%s: pkg is n/a (%s), xmod is %s (%s)", r.ID, p.Reason, r.State, r.Reason)
			} else if p.State == "todo" && r.State == "template" {
				t.Errorf("%s: pkg is todo, xmod is a template", r.ID)
			} else if p.State == "template" && r.State == "n/a" {
				t.Errorf("%s: pkg is a template, xmod is n/a (%s)", r.ID, r.Reason)
			}
		}
		if n != len(pkg) {
			t.Errorf("%s: %d xmod cells, %d pkg cells", lang, n, len(pkg))
		}
	}
}

// Every todo cell of every matrix (G13, return, xmod, async) of the committed tree has a reason (SPEC §7).
func TestTodoCellsHaveReason(t *testing.T) {
	sum, err := BuildSummary("../..")
	if err != nil {
		t.Fatal(err)
	}
	for name, set := range map[string]map[string]*ComboLang{"combos": sum.Combos, "return": sum.CombosRet, "xmod": sum.CombosXmod, "async": sum.CombosAsync} {
		for lang, l := range set {
			for _, r := range l.Rows {
				if r.State == "todo" && strings.TrimSpace(r.Reason) == "" {
					t.Errorf("%s %s: todo cell %s has no reason", name, lang, r.ID)
				}
			}
		}
	}
}

// G18: the async matrix exists only with a combos/<lang>/async tree; each language has the cells of its own contexts in both directions
// (`@<ctx>` and `@<ctx>:ret`), counted by the `dir` of the rows; a cell is n/a by the pkg cell, async/na.json or ret/na.json, else todo with
// the reason of async/todo.json; --no-todo does check them (no exception).
func TestCombosAsyncMatrix(t *testing.T) {
	tmp := t.TempDir()
	if err := copyTree("testdata", tmp); err != nil {
		t.Fatal(err)
	}
	if sum, err := BuildSummary(tmp); err != nil || sum.CombosAsync != nil || strings.Contains(combosAsyncSection(sum), "###") {
		t.Fatalf("no async tree: %v %+v", err, sum.CombosAsync)
	}
	w := func(rel, s string) {
		p := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("templates/go/combos/na.json", `{"ifstmt--if@pkg":"n/a: the fixture has no second package"}`)
	w("combos/go/fixtures/basiclit/fixture.go", "package x\n") // the pkg cell has its fixture and truth, so the cells below are not todo by it
	w("combos/go/truth/basiclit.flow.jsonl", "")
	w("combos/go/return/fixtures/basiclit/fixture.go", "package x\n") // and the return pkg cell, which the :ret cells follow
	w("combos/go/return/truth/basiclit.flow.jsonl", "")
	w("combos/go/async/truth/basiclit.flow.jsonl", `{"id":"x--go","ctx":"go"}`+"\n"+`{"id":"x--go--ret","ctx":"go","dir":"ret"}`+"\n"+`{"id":"y--go--ret","ctx":"go","dir":"ret"}`+"\n")
	w("templates/go/combos/ret/na.json", `{"ifstmt--if":"n/a: no return there"}`)
	w("templates/go/combos/async/go.ret.tmpl", "{BODY}{RET}") // a context has return cells once it has a return template: go and chan do, wg does not
	w("templates/go/combos/async/chan.ret.tmpl", "{BODY}{RET}")
	w("templates/go/combos/async/todo.json", `{"wg":"harness limit"}`)
	w("templates/go/combos/async/na.json", `{"chan:ret":"n/a: the language says so"}`)
	sum, err := BuildSummary(tmp)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ComboRow{}
	for _, r := range sum.CombosAsync["go"].Rows {
		got[r.ID] = r
	}
	if r := got["go-basiclit@go"]; r.State != "template" || r.FlowRows != 1 {
		t.Errorf("argument cell = %+v", r)
	}
	if r := got["go-basiclit@go:ret"]; r.State != "template" || r.FlowRows != 2 {
		t.Errorf("return cell = %+v", r)
	}
	if r := got["go-basiclit@wg"]; r.State != "todo" || r.Reason != "harness limit" {
		t.Errorf("wg cell = %+v", r)
	}
	if r := got["go-basiclit@chan:ret"]; r.State != "n/a" || r.Reason != "the language says so" {
		t.Errorf("chan:ret cell = %+v", r)
	}
	if r := got["go-ifstmt--if@go"]; r.State != "n/a" || r.Reason != "the fixture has no second package" {
		t.Errorf("a cell whose pkg cell is n/a = %+v", r)
	}
	if got["go-basiclit@wg:ret"].ID != "" || !slices.Equal(sum.CombosAsync["go"].NotBuilt, []string{"wg:ret"}) {
		t.Errorf("a context with no return template has a return cell, or is not in not_built: %v", sum.CombosAsync["go"].NotBuilt)
	}
	if got["go-basiclit@await"].ID != "" || sum.CombosAsync["rust"] != nil {
		t.Error("a context of another language, or a language without the tree, has cells")
	}
	for _, c := range append(append([]string{}, sum.Combos["go"].Contexts...), sum.CombosRet["go"].Contexts...) {
		if combos.IsAsync(c) {
			t.Errorf("context %s is in the G13 or return matrix", c)
		}
	}
	var todo bool
	for _, e := range CheckCombosNoTodo(tmp, "go") {
		todo = todo || strings.Contains(e, "@wg")
	}
	if !todo {
		t.Error("a todo async cell is a failure of --no-todo")
	}
}

// G22: the dyn matrix has the cells of the dyn contexts of the language, in both directions, from combos/<lang>/dyn; the base matrices do not
// have them, and a language without the tree has no matrix.
func TestCombosDynMatrix(t *testing.T) {
	tmp := t.TempDir()
	if err := copyTree("testdata", tmp); err != nil {
		t.Fatal(err)
	}
	if sum, err := BuildSummary(tmp); err != nil || sum.CombosDyn != nil || strings.Contains(combosDynSection(sum), "###") {
		t.Fatalf("no dyn tree: %v %+v", err, sum.CombosDyn)
	}
	w := func(rel, s string) {
		p := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("templates/go/combos/na.json", `{"ifstmt--if@pkg":"n/a: the fixture has no second package"}`)
	w("combos/go/fixtures/basiclit/fixture.go", "package x\n") // the pkg cell has its fixture and truth, so the cells below are not todo by it
	w("combos/go/truth/basiclit.flow.jsonl", "")
	w("combos/go/return/fixtures/basiclit/fixture.go", "package x\n") // and the return pkg cell, which the :ret cells follow
	w("combos/go/return/truth/basiclit.flow.jsonl", "")
	w("combos/go/dyn/truth/basiclit.flow.jsonl", `{"id":"x--reflect-call","ctx":"reflect-call"}`+"\n"+`{"id":"x--reflect-call--ret","ctx":"reflect-call","dir":"ret"}`+"\n")
	w("templates/go/combos/ret/na.json", `{"ifstmt--if":"n/a: no return there"}`)
	w("templates/go/combos/dyn/reflect-call.ret.tmpl", "{BODY}{RET}") // a context has return cells once it has a return template
	sum, err := BuildSummary(tmp)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ComboRow{}
	for _, r := range sum.CombosDyn["go"].Rows {
		got[r.ID] = r
	}
	if r := got["go-basiclit@reflect-call"]; r.State != "template" || r.FlowRows != 1 {
		t.Errorf("argument cell = %+v", r)
	}
	if r := got["go-basiclit@reflect-call:ret"]; r.State != "template" || r.FlowRows != 1 {
		t.Errorf("return cell = %+v", r)
	}
	if got["go-basiclit@reflect-index:ret"].ID != "" || !slices.Equal(sum.CombosDyn["go"].NotBuilt, []string{"reflect-method:ret", "reflect-index:ret"}) {
		t.Errorf("a context with no return template has a return cell, or is not in not_built: %v", sum.CombosDyn["go"].NotBuilt)
	}
	if got["go-basiclit@dynamic-call"].ID != "" || sum.CombosDyn["dart"] != nil {
		t.Error("a context of another language, or a language without the tree, has cells")
	}
	for _, c := range append(append([]string{}, sum.Combos["go"].Contexts...), sum.CombosRet["go"].Contexts...) {
		if combos.IsDyn(c) {
			t.Errorf("context %s is in the G13 or return matrix", c)
		}
	}
}

// G23: the nest matrix has the cells of the ordered pairs, in both directions, for the fixtures of nest/fixtures.json only (with their E
// representative and control), from combos/<lang>/nest; a language without the tree has no matrix, and the other matrices have no pair.
func TestCombosNestMatrix(t *testing.T) {
	tmp := t.TempDir()
	if err := copyTree("testdata", tmp); err != nil {
		t.Fatal(err)
	}
	if sum, err := BuildSummary(tmp); err != nil || sum.CombosNest != nil || strings.Contains(combosNestSection(sum), "###") {
		t.Fatalf("no nest tree: %v %+v", err, sum.CombosNest)
	}
	w := func(rel, s string) {
		p := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("templates/go/combos/na.json", `{"ifstmt--if@pkg":"n/a: the fixture has no second package"}`)
	w("templates/go/combos/ret/na.json", `{"ifstmt--if":"n/a: no return there"}`)
	w("templates/go/combos/nest/fixtures.json", `{"basiclit":"literal"}`)
	w("combos/go/fixtures/basiclit/fixture.go", "package x\n") // the pkg cell has its fixture and truth, so the cells below are not todo by it
	w("combos/go/truth/basiclit.flow.jsonl", "")
	w("combos/go/return/fixtures/basiclit/fixture.go", "package x\n") // and the return pkg cell, which the :ret cells follow
	w("combos/go/return/truth/basiclit.flow.jsonl", "")
	w("combos/go/nest/truth/basiclit.flow.jsonl", `{"id":"x--call+closure","ctx":"call+closure"}`+"\n"+`{"id":"x--call+closure--ret","ctx":"call+closure","dir":"ret"}`+"\n")
	sum, err := BuildSummary(tmp)
	if err != nil {
		t.Fatal(err)
	}
	n := sum.CombosNest["go"]
	if len(n.Contexts) != 23 || n.Counts.BaseRows != 1 || n.Counts.Cells != 46 {
		t.Errorf("%d contexts, counts %+v: want 23 pairs, one fixture, 46 cells", len(n.Contexts), n.Counts)
	}
	got := map[string]ComboRow{}
	for _, r := range n.Rows {
		got[r.ID] = r
	}
	if r := got["go-basiclit@call+closure"]; r.State != "template" || r.FlowRows != 1 {
		t.Errorf("argument cell = %+v", r)
	}
	if r := got["go-basiclit@call+closure:ret"]; r.State != "template" || r.FlowRows != 1 {
		t.Errorf("return cell = %+v", r)
	}
	if r := got["go-basiclit@closure+call"]; r.State != "todo" {
		t.Errorf("a pair with no rows = %+v", r)
	}
	if sum.CombosNest["dart"] != nil {
		t.Error("a language without the tree has a matrix")
	}
}

// SPEC §7: a fixture whose pkg cell is todo (no fixture or truth in combos/<lang>) is todo in the other trees too, as one whose pkg cell is
// n/a is n/a, even when the tree has rows of its own.
func TestComboTreeInheritsPkgTodo(t *testing.T) {
	tmp := t.TempDir()
	if err := copyTree("testdata", tmp); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "templates/go/combos/na.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(tmp, "combos/go/xmod/truth/basiclit.flow.jsonl")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{"id":"x--xmod","combo":"go-basiclit@xmod","ctx":"xmod"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum, err := BuildSummary(tmp)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range sum.CombosXmod["go"].Rows {
		if r.ID == "go-basiclit@xmod" && r.State != "todo" {
			t.Errorf("xmod cell of a fixture with no pkg cell = %+v", r)
		}
	}
}

// SPEC §7: the :ret cells of a tree follow the pkg cell of the return direction (combos/<lang>/return), not the argument one.
func TestComboTreeRetInheritsReturnPkgTodo(t *testing.T) {
	tmp := t.TempDir()
	if err := copyTree("testdata", tmp); err != nil {
		t.Fatal(err)
	}
	w := func(rel, s string) {
		p := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("templates/go/combos/na.json", `{}`)
	w("templates/go/combos/ret/na.json", `{}`)
	w("templates/go/combos/nest/fixtures.json", `{"basiclit":"literal"}`)
	w("combos/go/fixtures/basiclit/fixture.go", "package x\n") // only the argument pkg cell is built
	w("combos/go/truth/basiclit.flow.jsonl", "")
	w("combos/go/nest/truth/basiclit.flow.jsonl", `{"id":"x--call+closure","ctx":"call+closure"}`+"\n"+`{"id":"x--call+closure--ret","ctx":"call+closure","dir":"ret"}`+"\n")
	sum, err := BuildSummary(tmp)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range sum.CombosNest["go"].Rows {
		got[r.ID] = r.State
	}
	if got["go-basiclit@call+closure"] != "template" || got["go-basiclit@call+closure:ret"] != "todo" {
		t.Errorf("states = %q, %q: want template and todo", got["go-basiclit@call+closure"], got["go-basiclit@call+closure:ret"])
	}
}
