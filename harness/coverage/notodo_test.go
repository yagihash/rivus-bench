package coverage

import (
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
	if got := CheckNoTodo(clean, []table.Meaning{{Row: "A"}}); len(got) != 0 {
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
	todo := strings.Join(CheckNoTodo([]table.Row{{Kind: "T", Variant: "-", State: "todo"}}, []table.Meaning{{Row: "T"}}), "\n")
	if !strings.Contains(todo, "state todo") || strings.Contains(todo, "flow truth") {
		t.Errorf("todo row with a meaning entry: %q", todo)
	}
	if strings.Contains(got, `kind "A"`) || strings.Contains(got, `kind "C"`) {
		t.Errorf("clean rows reported:\n%s", got)
	}
}
