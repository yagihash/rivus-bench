package combos

import (
	"bytes"
	"os"
	"path/filepath"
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
