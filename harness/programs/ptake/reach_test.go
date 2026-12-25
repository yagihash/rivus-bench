package ptake

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The committed programs of every language load: their reach.json passes the checks that need no run and, outside Go, their committed
// truth has the file and pkg that the committed Go truth gives. This test runs on any change of a template, so it is what fails when a
// change takes a Go program again and leaves the other languages' truth behind: their CI jobs do not run on a change of Go alone.
func TestLoadCommittedPrograms(t *testing.T) {
	const root = "../../.."
	for _, lang := range []string{"go", "dart", "rust"} {
		dirs, err := filepath.Glob(filepath.Join(root, "templates", lang, "programs", "*", "reach.json"))
		if err != nil || len(dirs) == 0 {
			t.Fatalf("%s: no programs (%v)", lang, err)
		}
		for _, f := range dirs {
			name := filepath.Base(filepath.Dir(f))
			p, err := Load(root, Lang{Name: lang}, name)
			if err != nil {
				t.Errorf("%s: %v", lang, err)
				continue
			}
			if lang != "go" {
				checkGoLayout(t, filepath.Join(root, "programs", lang, "truth", name+".flow.jsonl"), p.goRows)
			}
		}
	}
}

// checkGoLayout checks the file and pkg of the reached rows of a committed flow truth: those of the Go row with the same id, and where
// Go reaches no such row, those of the directories of the row's own hops.
func checkGoLayout(t *testing.T, truth string, goRows map[string][]string) {
	t.Helper()
	b, err := os.ReadFile(truth)
	if err != nil {
		t.Error(err)
		return
	}
	layout := func(ctxs []string) string {
		var out []string
		for _, c := range layoutCtxs {
			if slices.Contains(ctxs, c) {
				out = append(out, c)
			}
		}
		return strings.Join(out, ",")
	}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var row struct {
			ID   string   `json:"id"`
			Flow bool     `json:"flow"`
			Ctxs []string `json:"ctxs"`
			Hops []hop    `json:"hops"`
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Errorf("%s: %v", truth, err)
			return
		}
		if !row.Flow {
			continue
		}
		want, ok := goRows[row.ID]
		if !ok {
			for _, h := range row.Hops {
				want = append(want, h.layoutCtx())
			}
		}
		if got := layout(row.Ctxs); got != layout(want) {
			t.Errorf("%s: %s: file and pkg are %q, want %q (SPEC §8: the Go layout; take this language again)", truth, row.ID, got, layout(want))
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
