package combos

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The committed combos/dart/fixtures are what the generator writes now, from the committed templates, tables and reps.json.
func TestDartFixturesAreCurrent(t *testing.T) {
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, d := range []string{"templates", "harness"} {
		if err := os.Symlink(filepath.Join(abs, d), filepath.Join(root, d)); err != nil {
			t.Fatal(err)
		}
	}
	reps, err := os.ReadFile(Path(abs, "dart"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(Path(root, "dart")), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path(root, "dart"), reps, 0o644); err != nil {
		t.Fatal(err)
	}
	if strs, err := os.ReadFile(PathOf(abs, "dart", "string")); err == nil {
		if err := os.WriteFile(PathOf(root, "dart", "string"), strs, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := GenerateDartFixtures(root); err != nil {
		t.Fatal(err)
	}
	n := 0
	err = filepath.WalkDir(filepath.Join(root, "combos", "dart", "fixtures"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		got, _ := os.ReadFile(p)
		want, err := os.ReadFile(filepath.Join(abs, rel))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s differs from the committed file (run harness gen-combos -lang dart)", rel)
		}
		if strings.Contains(string(got), "<<hop:") || strings.Contains(string(got), "<<def:") || strings.Contains(string(got), "{BODY}") {
			t.Errorf("%s: a marker is left", rel)
		}
		n++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Error("no fixture generated")
	}
	// and nothing is committed that the generator no longer writes
	err = filepath.WalkDir(filepath.Join(abs, "combos", "dart", "fixtures"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(abs, p)
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("%s is committed but not generated", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The argument-direction struct lists the contexts that combos/dart/_meta.json lists.
func TestArgDartDirMatchesMeta(t *testing.T) {
	root := filepath.Join("..", "..")
	d, err := argDartDir(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "combos", "dart", "_meta.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Contexts []string `json:"contexts"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.ctxs, m.Contexts) || len(d.ctxs) == 0 {
		t.Errorf("argDartDir contexts %v, _meta.json %v", d.ctxs, m.Contexts)
	}
}
