package truthdiff

import (
	"fmt"
	"strings"
	"testing"
)

const cfFlow = `{"fixture":"f","id":"x--closure","combo":"go-f@closure","ctx":"closure","flow":true,"func":"a","implicit":false,"sink":"c.go:5:1","source":"c.go:3:1","hops":[{"edge":"capture","site":"c.go:4:1"},{"edge":"closure-call","site":"c.go:6:1","callee":"c.go:2:1 func-lit"}]}` + "\n"

func comboTree(t *testing.T, flow string) Tree {
	return tree(t, map[string]string{"combos/go/truth/f.flow.jsonl": flow})
}

func comboDiff(t *testing.T, o, n Tree) []Change {
	t.Helper()
	cs, err := Diff(o, n, []string{"combo-flow", "combo-calls"})
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func TestComboAbsentIsNoChange(t *testing.T) {
	empty := tree(t, map[string]string{"truth/go/f.flow.jsonl": base})
	if cs, err := Diff(empty, empty, nil); err != nil || len(cs) != 0 {
		t.Fatalf("%v %v", cs, err)
	}
	d, err := Digests(empty, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k := range d {
		if strings.HasPrefix(k, "combo-") {
			t.Errorf("digest of %s with no rows", k)
		}
	}
	var b strings.Builder
	if err := WriteMarkdown(&b, Report{Old: "a", New: "b", Changes: []Change{{Kind: "flow", Class: Added, Lang: "go", Fixture: "f", Key: "k", Reason: NewSyntax}}}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "combo") {
		t.Errorf("summary mentions combos:\n%s", b.String())
	}
}

func TestComboAddedMovedAndReason(t *testing.T) {
	cs := comboDiff(t, comboTree(t, ""), comboTree(t, cfFlow))
	if len(cs) != 1 || cs[0].Class != Added || cs[0].Key != "go/f/x--closure" || cs[0].Ctx != "closure" {
		t.Fatalf("got %+v", cs)
	}
	if got := structure(cs[0], map[string]bool{}, nil); got != NewProgram {
		t.Errorf("reason %q", got)
	}
	moved := strings.Replace(cfFlow, "c.go:6:1", "c.go:9:1", 1)
	if cs = comboDiff(t, comboTree(t, cfFlow), comboTree(t, moved)); len(cs) != 1 || cs[0].Class != Moved {
		t.Errorf("moved hop: %+v", cs)
	}
	edge := strings.Replace(cfFlow, "capture", "field-load", 1)
	if cs = comboDiff(t, comboTree(t, cfFlow), comboTree(t, edge)); len(cs) != 1 || cs[0].Class != Fields {
		t.Errorf("changed edge: %+v", cs)
	}
}

func TestComboCallsAndCoverageCells(t *testing.T) {
	calls := `{"site":"c.go:6:1","callee":"c.go:2:1 func-lit","implicit":false,"kind":"call","ctx":"closure"}` + "\n"
	cs, err := Diff(tree(t, nil), tree(t, map[string]string{"combos/go/truth/f.calls.jsonl": calls}), []string{"combo-calls"})
	if err != nil || len(cs) != 1 || cs[0].Kind != "combo-calls" || cs[0].Ctx != "closure" {
		t.Fatalf("%+v %v", cs, err)
	}
	doc := func(state string) []byte {
		return []byte(fmt.Sprintf(`{"combos":{"go":{"contexts":["closure"],"rows":[{"id":"go-f@closure","kind":"k","variant":"v","fixture":"f","ctx":"closure","state":%q,"reps":3,"flow_rows":9,"calls_rows":4}]}}}`, state))
	}
	rows, err := rowsOfJSON(doc("template"))
	if err != nil || len(rows) != 1 || rows[0].Key != "go-f@closure" || rows[0].Ctx != "closure" || rows[0].Lang != "go" {
		t.Fatalf("%+v %v", rows, err)
	}
	if _, ok := rows[0].Fields["variant"]; ok {
		t.Errorf("variant is compared: %v", rows[0].Fields)
	}
	if got := structure(Change{Kind: "coverage", Class: Added, Lang: "go", Fixture: "f", Ctx: "closure"}, map[string]bool{}, nil); got != NewProgram {
		t.Errorf("coverage reason %q", got)
	}
}

// A combos cell's `arch` is compared as a field: a cell that gains it is a fields change, not an added or removed row.
func TestComboCellArchIsAField(t *testing.T) {
	doc := func(arch string) []byte {
		return []byte(`{"combos":{"rust":{"contexts":["closure"],"rows":[{"id":"rust-f@closure","kind":"k","variant":"v","fixture":"f","ctx":"closure","state":"template",` + arch + `"reps":3,"flow_rows":9,"calls_rows":4}]}}}`)
	}
	oldRows, err := rowsOfJSON(doc(""))
	if err != nil {
		t.Fatal(err)
	}
	newRows, err := rowsOfJSON(doc(`"arch":"x86_64",`))
	if err != nil {
		t.Fatal(err)
	}
	if newRows[0].Fields["arch"] != "x86_64" || oldRows[0].Fields["arch"] != nil {
		t.Errorf("arch is not a compared field: old %v, new %v", oldRows[0].Fields, newRows[0].Fields)
	}
}

func TestComboCheckKeys(t *testing.T) {
	o := map[string]string{"combos/go/truth/f.flow.jsonl": cfFlow}
	n := map[string]string{"combos/go/truth/f.flow.jsonl": ""}
	check := func(allow []KeyChange) []Change {
		cs, err := Diff(tree(t, o), tree(t, n), []string{"combo-flow"})
		if err != nil {
			t.Fatal(err)
		}
		return RemovedKeys(cs, allow)
	}
	if got := check(nil); len(got) != 1 {
		t.Fatalf("lost key not reported: %+v", got)
	}
	for _, e := range []KeyChange{{Kind: "flow", Lang: "go", Fixture: "f"}, {Kind: "flow", Lang: "go", Fixture: "f", ID: "x"}} {
		e.Reason = "r"
		if got := check([]KeyChange{e}); len(got) != 0 {
			t.Errorf("%+v: %+v", e, got)
		}
	}
	if got := check([]KeyChange{{Kind: "flow", Lang: "go", Fixture: "f", ID: "y", Reason: "r"}}); len(got) != 1 {
		t.Errorf("other id allowed: %+v", got)
	}
	if !(KeyChange{Kind: "coverage", Lang: "go", Fixture: "f--v"}).covers(Change{Kind: "coverage", Key: "go-f--v@closure"}) {
		t.Error("coverage entry does not cover its combo cell")
	}
}

func TestComboDigestStable(t *testing.T) {
	a, err := Digests(comboTree(t, ""), []string{"combo-flow"})
	b, err2 := Digests(comboTree(t, ""), []string{"combo-flow"})
	if err != nil || err2 != nil || len(a) != len(b) {
		t.Fatalf("%v %v %v %v", a, b, err, err2)
	}
	d, _ := Digests(comboTree(t, cfFlow), []string{"combo-flow"})
	m := strings.Replace(cfFlow, "c.go:6:1", "c.go:9:1", 1)
	e, _ := Digests(comboTree(t, m), []string{"combo-flow"})
	if d["combo-flow"] == "" || d["combo-flow"] != e["combo-flow"] {
		t.Errorf("digest depends on hop positions: %v %v", d, e)
	}
}

func TestComboReleaseBodySize(t *testing.T) {
	ctxs := []string{"call", "file", "pkg", "generic", "iface", "closure", "field", "elem", "ref"}
	var cs []Change
	for _, lang := range []string{"go", "dart", "rust"} {
		for _, kind := range []string{"combo-flow", "combo-calls"} {
			for pr := 1; pr <= 5; pr++ {
				for _, ctx := range ctxs {
					for i := 0; i < 3; i++ {
						cs = append(cs, Change{Kind: kind, Class: Added, Lang: lang, Fixture: fmt.Sprintf("fx%d", i), Key: fmt.Sprintf("%s/%d/%s/%d", lang, pr, ctx, i), Reason: NewProgram, PR: 400 + pr, Ctx: ctx})
					}
				}
			}
		}
	}
	r := Report{Old: "v0.5.2", New: "v0.6.0", Changes: cs, Digests: map[string]string{"combo-flow": "abc", "combo-calls": "def"}}
	var b strings.Builder
	if err := WriteMarkdownBudget(&b, r, 1, "the asset"); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if len(out) >= 20000 {
		t.Errorf("body is %d characters", len(out))
	}
	for _, want := range []string{"| combo-flow | 405 |", "| combo-calls | 405 |", "new-program", "closure: ", "## combo-flow (", "#405"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}

const retFlow = `{"fixture":"f","id":"x--closure","dir":"ret","combo":"go-f@closure:ret","ctx":"closure","flow":true,"func":"a","implicit":false,"sink":"c.go:5:1","source":"c.go:3:1","hops":[{"edge":"return","site":"c.go:4:1"}]}` + "\n"

func retTree(t *testing.T, flow string) Tree {
	return tree(t, map[string]string{"combos/go/return/truth/f.flow.jsonl": flow})
}

var retKinds = []string{"combo-flow", "combo-calls", "combo-ret-flow", "combo-ret-calls"}

func TestComboRetAbsentIsNoChange(t *testing.T) {
	cs, err := Diff(tree(t, nil), tree(t, map[string]string{"combos/go/return/_meta.json": "{}"}), retKinds)
	if err != nil || len(cs) != 0 {
		t.Fatalf("%v %v", cs, err)
	}
}

func TestComboRetKindsAreApart(t *testing.T) {
	calls := `{"site":"c.go:6:1","callee":"c.go:2:1 func-lit","implicit":false,"kind":"call","ctx":"closure","dir":"ret"}` + "\n"
	n := tree(t, map[string]string{"combos/go/return/truth/f.flow.jsonl": retFlow, "combos/go/return/truth/f.calls.jsonl": calls})
	cs, err := Diff(tree(t, nil), n, retKinds)
	if err != nil || len(cs) != 2 {
		t.Fatalf("%+v %v", cs, err)
	}
	for _, c := range cs {
		if c.Class != Added || (c.Kind != "combo-ret-flow" && c.Kind != "combo-ret-calls") || c.Ctx != "closure" {
			t.Errorf("got %+v", c)
		}
		if got := structure(c, map[string]bool{}, nil); got != NewProgram {
			t.Errorf("reason %q", got)
		}
	}
	if cs[0].Kind == "combo-ret-flow" && cs[0].Key != "go/ret/f/x--closure" {
		t.Errorf("key %q", cs[0].Key)
	}
}

func TestComboRetCoverageID(t *testing.T) {
	if ctx, ret, ok := comboCoverage("go-f@closure:ret"); ctx != "closure" || !ret || !ok {
		t.Errorf("%q %v %v", ctx, ret, ok)
	}
	if ctx, ret, ok := comboCoverage("go-f@closure"); ctx != "closure" || ret || !ok {
		t.Errorf("%q %v %v", ctx, ret, ok)
	}
	if _, _, ok := comboCoverage("go-f"); ok {
		t.Error("a base cell is a combo")
	}
}

func TestComboRetCheckKeys(t *testing.T) {
	check := func(allow []KeyChange) []Change {
		cs, err := Diff(retTree(t, retFlow), retTree(t, ""), retKinds)
		if err != nil {
			t.Fatal(err)
		}
		return RemovedKeys(cs, allow)
	}
	if got := check(nil); len(got) != 1 {
		t.Fatalf("lost key not reported: %+v", got)
	}
	for _, e := range []KeyChange{{Kind: "flow", Lang: "go", Fixture: "f"}, {Kind: "flow", Lang: "go", Fixture: "f", ID: "x"}} {
		e.Reason = "r"
		if got := check([]KeyChange{e}); len(got) != 0 {
			t.Errorf("%+v: %+v", e, got)
		}
	}
}

// A stray flow/calls file under return/ outside return/truth/ is not truth.
func TestReturnReadersIgnoreStrayFiles(t *testing.T) {
	n := tree(t, map[string]string{
		"combos/go/return/other/f.flow.jsonl":  retFlow,
		"combos/go/return/other/f.calls.jsonl": retFlow,
	})
	cs, err := Diff(tree(t, nil), n, retKinds)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 0 {
		t.Errorf("stray files were read: %v", cs)
	}
}

const xmodFlow = `{"fixture":"f","id":"x--xmod","combo":"go-f@xmod","ctx":"xmod","flow":true,"func":"a","implicit":false,"sink":"app/c.go:5:1","source":"app/c.go:3:1","hops":[{"edge":"arg-param","site":"app/c.go:4:1","callee":"lib/l.go:2:6 g"}]}` + "\n"

func xmodTree(t *testing.T, flow string) Tree {
	return tree(t, map[string]string{"combos/go/xmod/truth/f.flow.jsonl": flow})
}

var xmodKinds = append([]string{"combo-xmod-flow", "combo-xmod-calls"}, retKinds...)

// G17: the xmod tree has kinds of its own, the base and return readers do not see it, and a lost key is reported.
func TestComboXmodKinds(t *testing.T) {
	cs, err := Diff(tree(t, nil), tree(t, map[string]string{"combos/go/xmod/_meta.json": "{}"}), xmodKinds)
	if err != nil || len(cs) != 0 {
		t.Fatalf("an empty tree is no change: %v %v", cs, err)
	}
	cs, err = Diff(tree(t, nil), xmodTree(t, xmodFlow), xmodKinds)
	if err != nil || len(cs) != 1 {
		t.Fatalf("%+v %v", cs, err)
	}
	if c := cs[0]; c.Class != Added || c.Kind != "combo-xmod-flow" || c.Ctx != "xmod" || c.Key != "go/xmod/f/x--xmod" {
		t.Errorf("got %+v", c)
	}
	if got := cs[0].paths(); len(got) != 1 || got[0] != "combos/go/xmod/truth/f.flow.jsonl" {
		t.Errorf("paths %v", got)
	}
	if ctx, _, ok := comboCoverage("go-f@xwork"); !ok || ctx != "xwork" || !(Change{Key: "go-f@xwork"}).isXmodCell() {
		t.Error("an xwork cell is a combo cell of the xmod tree")
	}
}

func TestComboXmodCheckKeys(t *testing.T) {
	check := func(allow []KeyChange) []Change {
		cs, err := Diff(xmodTree(t, xmodFlow), xmodTree(t, ""), xmodKinds)
		if err != nil {
			t.Fatal(err)
		}
		return RemovedKeys(cs, allow)
	}
	if got := check(nil); len(got) != 1 {
		t.Fatalf("lost key not reported: %+v", got)
	}
	if got := check([]KeyChange{{Kind: "flow", Lang: "go", Fixture: "f", ID: "x"}}); len(got) != 0 {
		t.Errorf("an entry of the base id does not cover it: %+v", got)
	}
}

// A fixture of the xmod tree has the contexts xmod and xwork, whose callees inside lib/ can be at one site: the ctx is part of the calls
// key there, and only there.
func TestComboXmodCallsKeyHasCtx(t *testing.T) {
	row := func(ctx string) string {
		return fmt.Sprintf(`{"fixture":"f","combo":"go-f@%s","ctx":"%s","site":"lib/c.go:5:2","callee":"lib/c.go:3:6 func-lit","implicit":true}`+"\n", ctx, ctx)
	}
	both := tree(t, map[string]string{"combos/go/xmod/truth/f.calls.jsonl": row("xmod") + row("xwork")})
	if _, err := Diff(both, both, []string{"combo-xmod-calls"}); err != nil {
		t.Errorf("two contexts at one site: %v", err)
	}
	twice := tree(t, map[string]string{"combos/go/xmod/truth/f.calls.jsonl": row("xmod") + row("xmod")})
	if _, err := Diff(twice, twice, []string{"combo-xmod-calls"}); err == nil {
		t.Error("one context twice at one site passed")
	}
}

const asyncFlow = `{"fixture":"f","id":"x--go","combo":"go-f@go","ctx":"go","flow":true,"func":"a","implicit":false,"sink":"fixture.go:5:1","source":"fixture.go:3:1","hops":[{"edge":"arg-param","site":"fixture.go:4:1","callee":"fixture.go:2:6 g"}]}` + "\n" +
	`{"fixture":"f","id":"x--go--ret","combo":"go-f@go:ret","ctx":"go","dir":"ret","flow":true,"func":"a","implicit":false,"sink":"fixture.go:9:1","source":"fixture.go:3:1","hops":[]}` + "\n"

func asyncTree(t *testing.T, flow string) Tree {
	return tree(t, map[string]string{"combos/go/async/truth/f.flow.jsonl": flow})
}

// G18: the async tree has kinds of its own (both directions in one file), the other readers do not see it, a lost key is reported, and an
// added row or cell whose base fixture exists is a new variant.
func TestComboAsyncKinds(t *testing.T) {
	kinds := append([]string{"combo-async-flow", "combo-async-calls"}, xmodKinds...)
	cs, err := Diff(tree(t, nil), asyncTree(t, asyncFlow), kinds)
	if err != nil || len(cs) != 2 {
		t.Fatalf("%+v %v", cs, err)
	}
	if c := cs[0]; c.Class != Added || c.Kind != "combo-async-flow" || c.Ctx != "go" || c.Key != "go/async/f/x--go" {
		t.Errorf("got %+v", c)
	}
	if got := cs[0].paths(); len(got) != 1 || got[0] != "combos/go/async/truth/f.flow.jsonl" {
		t.Errorf("paths %v", got)
	}
	for _, id := range []string{"go-f@wg", "go-f@wg:ret"} {
		c := Change{Kind: "coverage", Key: id, Lang: "go", Fixture: "f", Ctx: "wg"}
		if !c.isAsyncCell() || !c.isXmodRow() || c.paths()[0] != "combos/go/async/truth/f.*" || c.fallbackPaths()[0] != "combos/go/async/fixtures/f" {
			t.Errorf("%s is not an async cell: %v", id, c.paths())
		}
	}
	if (Change{Key: "go-f@call:ret"}).isAsyncCell() {
		t.Error("a return cell of G14 is no async cell")
	}
	lost, err := Diff(asyncTree(t, asyncFlow), asyncTree(t, ""), kinds)
	if err != nil || len(RemovedKeys(lost, nil)) != 2 || len(RemovedKeys(lost, []KeyChange{{Kind: "flow", Lang: "go", Fixture: "f", ID: "x"}})) != 0 {
		t.Errorf("lost keys (an entry of the base id covers its combos): %+v %v", lost, err)
	}
}

// G22: the dyn tree has kinds of its own, like the async one: its rows are not read as another tree's, a cell of a dyn context points to the
// dyn tree, and an added row whose base fixture exists is a new variant.
func TestComboDynKinds(t *testing.T) {
	flow := strings.ReplaceAll(strings.ReplaceAll(asyncFlow, "go-f@go", "go-f@reflect-call"), `"ctx":"go"`, `"ctx":"reflect-call"`)
	dyn := tree(t, map[string]string{"combos/go/dyn/truth/f.flow.jsonl": flow})
	kinds := append([]string{"combo-dyn-flow", "combo-dyn-calls", "combo-async-flow"}, xmodKinds...)
	cs, err := Diff(tree(t, nil), dyn, kinds)
	if err != nil || len(cs) != 2 {
		t.Fatalf("%+v %v", cs, err)
	}
	if c := cs[0]; c.Class != Added || c.Kind != "combo-dyn-flow" || c.Ctx != "reflect-call" || c.Key != "go/dyn/f/x--go" || !c.isXmodRow() {
		t.Errorf("got %+v", c)
	}
	if got := cs[0].paths(); len(got) != 1 || got[0] != "combos/go/dyn/truth/f.flow.jsonl" {
		t.Errorf("paths %v", got)
	}
	c := Change{Kind: "coverage", Key: "go-f@reflect-index:ret", Lang: "go", Fixture: "f", Ctx: "reflect-index"}
	if !c.isDynCell() || c.isAsyncCell() || c.paths()[0] != "combos/go/dyn/truth/f.*" || c.fallbackPaths()[0] != "combos/go/dyn/fixtures/f" {
		t.Errorf("not a dyn cell: %v", c.paths())
	}
}

// comboCallsTree is a combo-async tree of one fixture whose rows are given as JSON lines.
func comboCallsTree(t *testing.T, rows ...string) Tree {
	return tree(t, map[string]string{"combos/dart/async/truth/f.calls.jsonl": strings.Join(rows, "\n") + "\n"})
}

func comboCall(ctx, site, callee string) string {
	return fmt.Sprintf(`{"callee":%q,"ctx":%q,"fixture":"f","implicit":true,"kind":"std-callback","site":%q,"via":"std","via_entry":"StreamController.add"}`, callee, ctx, site)
}

func asyncCallsDiff(t *testing.T, o, n Tree) []Change {
	t.Helper()
	cs, err := Diff(o, n, []string{"combo-async-calls"})
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

// A context inserted before the old rows' functions shifts every position, and its own func-lit
// callee has the name of the old context's: the old rows are moved, never removed.
func TestComboCallsInsertedContextIsMoved(t *testing.T) {
	old := comboCallsTree(t, comboCall("listen", "f.dart:10:1", "f.dart:5:1 func-lit"), comboCall("listen", "f.dart:20:1", "f.dart:15:1 func-lit"))
	nw := comboCallsTree(t,
		comboCall("listen-async", "f.dart:10:1", "f.dart:5:1 func-lit"),
		comboCall("listen", "f.dart:40:1", "f.dart:35:1 func-lit"), comboCall("listen", "f.dart:50:1", "f.dart:45:1 func-lit"))
	cs := asyncCallsDiff(t, old, nw)
	if count(cs, Removed) != 0 || count(cs, Added) != 1 || count(cs, Moved) != 2 {
		t.Fatalf("%+v", cs)
	}
	for _, c := range cs {
		if c.Ambiguous {
			t.Fatalf("ambiguous: %+v", c)
		}
	}
}

// A row of a context that is gone is still removed.
func TestComboCallsRealRemoval(t *testing.T) {
	old := comboCallsTree(t, comboCall("listen", "f.dart:10:1", "f.dart:5:1 func-lit"), comboCall("await", "f.dart:20:1", "f.dart:15:1 func-lit"))
	nw := comboCallsTree(t, comboCall("listen", "f.dart:12:1", "f.dart:7:1 func-lit"))
	cs := asyncCallsDiff(t, old, nw)
	if count(cs, Removed) != 1 || count(cs, Moved) != 1 || count(cs, Added) != 0 {
		t.Fatalf("%+v", cs)
	}
}

// Two rows of a context became three: the pairing of that context is still a guess.
func TestComboCallsTrueAmbiguity(t *testing.T) {
	old := comboCallsTree(t, comboCall("listen", "f.dart:10:1", "f.dart:5:1 func-lit"), comboCall("listen", "f.dart:20:1", "f.dart:15:1 func-lit"))
	nw := comboCallsTree(t, comboCall("listen", "f.dart:11:1", "f.dart:6:1 func-lit"), comboCall("listen", "f.dart:21:1", "f.dart:16:1 func-lit"), comboCall("listen", "f.dart:31:1", "f.dart:26:1 func-lit"))
	cs := asyncCallsDiff(t, old, nw)
	if count(cs, Removed) != 2 || count(cs, Added) != 3 {
		t.Fatalf("%+v", cs)
	}
	for _, c := range cs {
		if !c.Ambiguous {
			t.Fatalf("not ambiguous: %+v", c)
		}
	}
}

// The positions in a hop's callee id are positions: shifted lines are moved, a changed name is not.
func TestComboFlowHopCalleePositionIsMoved(t *testing.T) {
	row := func(callee string) string {
		return fmt.Sprintf(`{"combo":"c","ctx":"listen","fixture":"f","flow":true,"id":"a--listen","hops":[{"callee":%q,"edge":"arg-param","site":"f.dart:9:9"}],"sink":"f.dart:1:1","source":"f.dart:2:2"}`, callee) + "\n"
	}
	mk := func(callee string) Tree {
		return tree(t, map[string]string{"combos/dart/async/truth/f.flow.jsonl": row(callee)})
	}
	diff := func(n Tree) []Change {
		cs, err := Diff(mk("f.dart:4:1 g"), n, []string{"combo-async-flow"})
		if err != nil {
			t.Fatal(err)
		}
		return cs
	}
	if cs := diff(mk("f.dart:44:1 g")); len(cs) != 1 || cs[0].Class != Moved {
		t.Fatalf("%+v", cs)
	}
	if cs := diff(mk("f.dart:4:1 h")); len(cs) != 1 || cs[0].Class != Fields {
		t.Fatalf("%+v", cs)
	}
}

// G23: the nest tree has kinds of its own: its rows are not read as another tree's, a cell of a nest pair (with :ret too) points to the nest tree,
// and an added row whose base fixture exists is a new variant.
func TestComboNestKinds(t *testing.T) {
	flow := strings.ReplaceAll(strings.ReplaceAll(asyncFlow, "go-f@go", "go-f@call+closure"), `"ctx":"go"`, `"ctx":"call+closure"`)
	nest := tree(t, map[string]string{"combos/go/nest/truth/f.flow.jsonl": flow})
	kinds := append([]string{"combo-nest-flow", "combo-nest-calls", "combo-dyn-flow", "combo-async-flow"}, xmodKinds...)
	cs, err := Diff(tree(t, nil), nest, kinds)
	if err != nil || len(cs) != 2 {
		t.Fatalf("%+v %v", cs, err)
	}
	if c := cs[0]; c.Class != Added || c.Kind != "combo-nest-flow" || c.Ctx != "call+closure" || c.Key != "go/nest/f/x--go" || !c.isXmodRow() {
		t.Errorf("got %+v", c)
	}
	if got := cs[0].paths(); len(got) != 1 || got[0] != "combos/go/nest/truth/f.flow.jsonl" {
		t.Errorf("paths %v", got)
	}
	for _, id := range []string{"go-f@iface+field", "go-f@iface+field:ret"} {
		c := Change{Kind: "coverage", Key: id, Lang: "go", Fixture: "f", Ctx: "iface+field"}
		if !c.isNestCell() || c.isDynCell() || c.isRetCell() && !strings.HasSuffix(id, ":ret") || c.paths()[0] != "combos/go/nest/truth/f.*" || c.fallbackPaths()[0] != "combos/go/nest/fixtures/f" {
			t.Errorf("%s is not a nest cell: %v", id, c.paths())
		}
	}
	if (Change{Key: "go-f@call:ret"}).isNestCell() {
		t.Error("a return cell of G14 is no nest cell")
	}
}

// value_dependent on a control row of combos/ or programs/ is compared as a field (not a verdict, not a move): the mark says how the take
// found the row's verdict, and the verdict itself is the same.
func TestValueDependentIsAFieldChange(t *testing.T) {
	ctrl := strings.Replace(cfFlow, `"flow":true`, `"flow":false`, 1)
	marked := strings.Replace(ctrl, `"flow":false`, `"flow":false,"value_dependent":true`, 1)
	cs := comboDiff(t, comboTree(t, ctrl), comboTree(t, marked))
	if len(cs) != 1 || cs[0].Class != Fields || cs[0].Kind != "combo-flow" {
		t.Errorf("combo: %+v", cs)
	}
	pctrl := strings.Replace(progRow, `"flow":true`, `"flow":false`, 1)
	pmarked := strings.Replace(pctrl, `"flow":false`, `"flow":false,"value_dependent":true`, 1)
	cs, err := Diff(progTree(t, pctrl, progCall), progTree(t, pmarked, progCall), progKinds)
	if err != nil || len(cs) != 1 || cs[0].Class != Fields || cs[0].Kind != "prog-flow" {
		t.Errorf("programs: %v %+v", err, cs)
	}
	pdata := strings.Replace(pctrl, `"flow":false`, `"flow":false,"data_dependent":true`, 1)
	cs, err = Diff(progTree(t, pctrl, progCall), progTree(t, pdata, progCall), progKinds)
	if err != nil || len(cs) != 1 || cs[0].Class != Fields || cs[0].Kind != "prog-flow" {
		t.Errorf("programs, data_dependent: %v %+v", err, cs)
	}
	palso := strings.Replace(pctrl, `"flow":false`, `"flow":false,"also_axes":["lookup"]`, 1)
	cs, err = Diff(progTree(t, pctrl, progCall), progTree(t, palso, progCall), progKinds)
	if err != nil || len(cs) != 1 || cs[0].Class != Fields || cs[0].Kind != "prog-flow" {
		t.Errorf("programs, also_axes: %v %+v", err, cs)
	}
}

func TestAsyncFallbackNamesCellTables(t *testing.T) {
	c := Change{Kind: "coverage", Key: "go-f@wg", Lang: "go", Fixture: "f", Ctx: "wg"}
	fb := strings.Join(c.fallbackPaths(), " ")
	for _, want := range []string{"templates/go/combos/async/na.json", "templates/go/combos/async/todo.json"} {
		if !strings.Contains(fb, want) {
			t.Errorf("fallback %q lacks %s", fb, want)
		}
	}
}

func TestTreeKeyKeepsContext(t *testing.T) {
	a := Change{Kind: "coverage", Key: "go-f@wg", Lang: "go", Fixture: "f", Ctx: "wg"}
	b := Change{Kind: "coverage", Key: "go-f@chan", Lang: "go", Fixture: "f", Ctx: "chan"}
	if a.treeKey() == b.treeKey() {
		t.Errorf("two contexts share the key %s", a.treeKey())
	}
}

func TestPerfRowChangesCountUnderPerf(t *testing.T) {
	for _, k := range []string{"perf-flow", "perf-meta"} {
		if got := SummaryKind(Change{Kind: k}); got != "perf" {
			t.Errorf("%s is counted under %q", k, got)
		}
	}
}
