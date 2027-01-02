package coverage

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/library"
)

// A cell of the library matrix is template with the count of its rows, or todo while its truth is not taken.
func TestLibraryCells(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "library/go/truth/ctor--main.flow.jsonl", "{}\n{}\n")
	ll, err := libraryCells(root, "go", []library.Cell{{Way: "ctor", Placement: library.Main}, {Way: "field", Placement: library.Main}})
	if err != nil || len(ll.Rows) != 2 {
		t.Fatalf("%v %+v", err, ll)
	}
	if want := (LibraryRow{ID: "go-library-ctor--main", Way: "ctor", Placement: "main", State: "template", Rows: 2}); ll.Rows[0] != want {
		t.Errorf("template: %+v", ll.Rows[0])
	}
	if r := ll.Rows[1]; r.State != "todo" || r.Reason != "no truth taken" || r.Rows != 0 {
		t.Errorf("todo: %+v", r)
	}
	md := librarySection(Summary{Library: map[string]*LibraryLang{"go": ll}})
	if !strings.Contains(md, "| `go-library-ctor--main` | template | 2 |") {
		t.Errorf("markdown:\n%s", md)
	}
}

// With no library/, coverage.json and COVERAGE.md say nothing of the set.
func TestLibraryAbsent(t *testing.T) {
	root := t.TempDir()
	sum, err := BuildSummary(root)
	if err != nil || sum.Library != nil || librarySection(sum) != "" {
		t.Errorf("a tree with no library has cells: %v %+v", err, sum.Library)
	}
	js, err := RenderJSON(root)
	if err != nil || strings.Contains(string(js), `"library"`) {
		t.Errorf("%v %s", err, js)
	}
	if errs, ok := CheckSetNoTodo(root, "go", "library"); !ok || len(errs) != 0 {
		t.Errorf("%v %v", ok, errs)
	}
}
