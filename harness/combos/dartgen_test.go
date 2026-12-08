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

func TestDartHoistForIn(t *testing.T) {
	decls := "Iterable<String> gen(String v) sync* {\n  yield v;\n}\nIterable<int> outer(int v) sync* {}"
	got, err := dartHoistForIn("  for (final x in gen(a)) {", decls, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"  final Iterable<String> ctxIt = gen(a);", "  for (final x in ctxIt) {"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, _ := dartHoistForIn("  for (var x in outer(a, b)) {", decls, 1); got[0] != "  final Iterable<int> ctxIt2 = outer(a, b);" || got[1] != "  for (var x in ctxIt2) {" {
		t.Errorf("second hoist: %q", got)
	}
	for _, l := range []string{"  for (final x in items) {", "  r = gen(a);", "  for (final x in a.gen(b)) {"} {
		if got, err := dartHoistForIn(l, decls, 0); err != nil || len(got) != 1 || got[0] != l {
			t.Errorf("%q must stay as it is, got %q, %v", l, got, err)
		}
	}
	if _, err := dartHoistForIn("  for (final x in other(a)) {", decls, 0); err == nil || !strings.Contains(err.Error(), "other") {
		t.Errorf("a callee with no Iterable declaration must be reported, got %v", err)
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
