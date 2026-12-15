package coverage

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

func TestCheckNoTodo(t *testing.T) {
	clean := []table.Row{
		{Kind: "A", Variant: "-", State: "template"},
		{Kind: "B", Variant: "-", State: "n/a", Reason: "x"},
		{Kind: "C", Variant: "v", State: "template", FlowReason: "no-value"},
	}
	if got := CheckNoTodo(clean, []table.Meaning{{Row: "A", Flows: []table.Flow{{ID: "a", Type: "string"}}}}); len(got) != 0 {
		t.Errorf("clean table: %v", got)
	}
	rows := append(clean, table.Row{Kind: "D", Variant: "-", State: "todo"}, table.Row{Kind: "E", Variant: "x", State: "template", FlowReason: "todo"})
	got := strings.Join(CheckNoTodo(rows, nil), "\n")
	for _, w := range []string{`kind "D", variant "-"): state todo`, `kind "E", variant "x"): flow truth no: todo`} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
	// a todo row that has a meaning entry reports its state only (its flow truth exists)
	todo := strings.Join(CheckNoTodo([]table.Row{{Kind: "T", Variant: "-", State: "todo"}}, []table.Meaning{{Row: "T", Flows: []table.Flow{{ID: "a", Type: "string"}}}}), "\n")
	if !strings.Contains(todo, "state todo") || strings.Contains(todo, "flow truth") {
		t.Errorf("todo row with a meaning entry: %q", todo)
	}
	if strings.Contains(got, `kind "A"`) || strings.Contains(got, `kind "C"`) {
		t.Errorf("clean rows reported:\n%s", got)
	}
}

func TestCheckNoTodoStringFlow(t *testing.T) {
	intOnly := table.Meaning{Row: "I", Flows: []table.Flow{{ID: "a"}}}
	row := func(sr string) []table.Row {
		return []table.Row{{Kind: "I", Variant: "-", State: "template", Reason: "r", StringReason: sr}}
	}
	if got := CheckNoTodo(row(""), []table.Meaning{intOnly}); len(got) != 1 || !strings.Contains(got[0], "neither a string flow nor string_reason") {
		t.Errorf("neither: %v", got)
	}
	if got := CheckNoTodo(row("int-only"), []table.Meaning{intOnly}); len(got) != 0 {
		t.Errorf("string_reason: %v", got)
	}
}

func TestCheckComboCells(t *testing.T) {
	cl := &ComboLang{Rows: []ComboRow{
		{ID: "go-a@call", State: "template"},
		{ID: "go-a@pkg", State: "n/a", Reason: "no second package"},
		{ID: "go-b@call", State: "todo"},
		{ID: "go-b@pkg", State: "n/a"},
		{ID: "go-c@pkg", State: "n/a", Reason: "Hard"},
	}}
	got := strings.Join(checkComboCells(cl), "\n")
	for _, w := range []string{"go-b@call: state todo", "go-b@pkg: n/a without", "go-c@pkg: n/a without"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
	if strings.Contains(got, "go-a@") {
		t.Errorf("clean cells reported:\n%s", got)
	}
	if checkComboCells(nil) != nil {
		t.Error("nil language")
	}
}

func TestCheckComboRetCells(t *testing.T) {
	sum := Summary{CombosRet: map[string]*ComboLang{"go": {NotBuilt: []string{"iface"}, Rows: []ComboRow{
		{ID: "go-a@call:ret", State: "template"},
		{ID: "go-b@call:ret", State: "todo"},
		{ID: "go-b@pkg:ret", State: "n/a"},
	}}}}
	got := strings.Join(checkComboCells(sum.CombosRet["go"]), "\n")
	for _, w := range []string{"go-b@call:ret: state todo", "go-b@pkg:ret: n/a without"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
	if strings.Contains(got, "go-a@") || strings.Contains(got, "iface") {
		t.Errorf("clean cells or a not-built context reported:\n%s", got)
	}
}

// the real tree on main has no todo cell and no n/a without a reason, in any language.
func TestCommittedCombosNoTodo(t *testing.T) {
	for _, l := range []string{"go", "dart", "rust"} {
		if got := CheckCombosNoTodo(filepath.Join("..", ".."), l); len(got) != 0 {
			t.Errorf("%s: %v", l, got)
		}
	}
}

// CheckSetNoTodo fails for a tree with one todo cell in the set, for each set that has the check, and is silent for a set that has none.
func TestCheckSetNoTodoEachSet(t *testing.T) {
	todo := &ComboLang{Rows: []ComboRow{{ID: "go-x@y", State: "todo", Reason: "r"}}}
	sum := &Summary{
		Combos: map[string]*ComboLang{"go": todo}, CombosRet: map[string]*ComboLang{"go": todo}, CombosAsync: map[string]*ComboLang{"go": todo},
		CombosDyn: map[string]*ComboLang{"go": todo}, CombosNest: map[string]*ComboLang{"go": todo},
	}
	for _, set := range []string{"combos", "combos-ret", "combos-async", "combos-dyn", "combos-nest"} {
		if errs, ok := checkComboSetNoTodo(sum, "go", set); !ok || len(errs) != 1 {
			t.Errorf("%s: ok=%v errs=%v", set, ok, errs)
		}
	}
	if _, ok := checkComboSetNoTodo(sum, "go", "stdlib"); ok {
		t.Error("stdlib has no such check")
	}

	root := t.TempDir()
	writeFile(t, root, "templates/go/programs/reqhandler/reach.json", reachJSON)
	writeFile(t, root, "programs/go/_meta.json", "{}") // a program with no truth
	writeFile(t, root, "axes/go/_meta.json", "{}")
	writeFile(t, root, "templates/go/axes/ctx.json", `{"axis":"ctx","variants":[{"name":"local","flow":["{SRC}","{SINK}"],"ctrl":["{SRC}","{SINK}()"]}]}`)
	writeFile(t, root, "codegen/go/_meta.json", "{}") // the plan's cells have no table
	for _, set := range []string{"programs", "axes", "codegen"} {
		if errs, ok := CheckSetNoTodo(root, "go", set); !ok || len(errs) == 0 {
			t.Errorf("%s: ok=%v errs=%v", set, ok, errs)
		}
	}
}
