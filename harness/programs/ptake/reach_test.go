package ptake

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The committed programs of every language load: their reach.json passes the checks that need no run and, outside Go, the truth of the
// Go program that gives file and pkg is there. This test runs on any change of a template.
func TestLoadCommittedPrograms(t *testing.T) {
	const root = "../../.."
	for _, lang := range []string{"go", "dart", "rust"} {
		dirs, err := filepath.Glob(filepath.Join(root, "templates", lang, "programs", "*", "reach.json"))
		if err != nil || len(dirs) == 0 {
			t.Fatalf("%s: no programs (%v)", lang, err)
		}
		for _, f := range dirs {
			if _, err := Load(root, Lang{Name: lang}, filepath.Base(filepath.Dir(f))); err != nil {
				t.Errorf("%s: %v", lang, err)
			}
		}
	}
}

// writeFiles writes the files below a new root.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, data := range files {
		f := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// Load takes the ctxs of the reached rows of the Go program; a program that Go has and has not taken is an error.
func TestLoadGoRows(t *testing.T) {
	const reach = `{"scenarios":["s"],"uses":{},"reach":[]}`
	files := map[string]string{
		"programs/dart/p/program.json": "{}", "templates/dart/programs/p/reach.json": reach,
	}
	load := func() (*Program, error) { return Load(writeFiles(t, files), Lang{Name: "dart"}, "p") }
	if p, err := load(); err != nil || p.goRows != nil {
		t.Fatalf("not in Go: %v", err)
	}
	files["templates/go/programs/p/reach.json"] = reach
	if _, err := load(); err == nil || !strings.Contains(err.Error(), "take Go first") {
		t.Fatalf("Go not taken: %v", err)
	}
	files["programs/go/truth/p.flow.jsonl"] = `{"id":"s--a--b","flow":true,"ctxs":["pkg"]}` + "\n" + `{"id":"s--a--c","flow":false}` + "\n"
	if p, err := load(); err != nil || len(p.goRows) != 1 || strings.Join(p.goRows["s--a--b"], ",") != "pkg" {
		t.Fatalf("%v", err)
	}
}
