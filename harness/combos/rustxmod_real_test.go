package combos

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// TestRustXmodAgreesWithPkg: on the committed data, xmod has a fixture for exactly the fixtures that have a pkg context and an E
// representative; its todo cells are the ones with no E representative (SPEC §8), so the two sets agree, and nothing xmod writes is stale.
func TestRustXmodAgreesWithPkg(t *testing.T) {
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	d, err := xmodRustDir(root) // fails when a fixture with no E representative has no todo cell
	if err != nil {
		t.Fatal(err)
	}
	reps, err := Read(root, "rust")
	if err != nil {
		t.Fatal(err)
	}
	var want, got []string
	for id, r := range reps {
		pkg, _ := os.Stat(filepath.Join(root, "combos", "rust", "fixtures", id, "ext", "src", "lib.rs"))
		if pkg != nil && r.E != "" {
			want = append(want, id)
		} else if r.E == "" && d.todo[id+"@xmod"] == "" && d.todo[id] == "" {
			t.Errorf("%s: no E representative, and no todo cell", id)
		}
	}
	ents, err := os.ReadDir(filepath.Join(root, "combos", "rust", "xmod", "fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		got = append(got, e.Name())
	}
	sort.Strings(want)
	sort.Strings(got)
	if len(want) != len(got) {
		t.Fatalf("xmod has %d fixtures, the pkg fixtures with an E representative are %d", len(got), len(want))
	}
	for i := range want {
		if want[i] != got[i] {
			t.Fatalf("xmod fixture %s, the pkg fixture with an E representative %s", got[i], want[i])
		}
	}
}
