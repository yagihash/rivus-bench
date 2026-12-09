package combos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// G18: the Dart async set has one fixture per fixture of the pkg set (a pkg n/a cell, or a todo fixture, has none), with a variant for
// each context and representative that is not an n/a or todo cell.
func TestGenerateAsyncDart(t *testing.T) {
	root, abs := xmodRoot(t, "dart")
	if err := GenerateAsync(root, "dart"); err != nil {
		t.Fatal(err)
	}
	if err := GenerateAsync(root, "go"); err == nil {
		t.Error("Go has no async generator yet, but GenerateAsync(go) did not fail")
	}
	na, err := dartNA(abs)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "combos", "dart", "async", "fixtures")
	ents, err := os.ReadDir(base)
	if err != nil || len(ents) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	for _, e := range ents {
		if na[e.Name()+"@pkg"] != "" {
			t.Errorf("%s has a pkg n/a cell, so it has no async fixture", e.Name())
		}
	}
	src, err := os.ReadFile(filepath.Join(base, "adjacentstrings", "fixture.dart"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"__await()", "__then()", "__listen()", "__awaitfor()"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("fixture.dart has no %s", want)
		}
	}
	if ls, err := os.ReadFile(filepath.Join(base, "forstatement--await-for", "fixture.dart")); err != nil || strings.Contains(string(ls), "__listen") {
		t.Errorf("forstatement--await-for@listen is n/a (na.json) but has variants (%v)", err)
	}
}
