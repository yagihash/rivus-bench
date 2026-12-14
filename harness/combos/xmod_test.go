package combos

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// xmodRoot is a root with the repository's templates, harness and reps files, where a generator may write.
func xmodRoot(t *testing.T, lang string) (root, abs string) {
	t.Helper()
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	root = t.TempDir()
	for _, d := range []string{"templates", "harness"} {
		if err := os.Symlink(filepath.Join(abs, d), filepath.Join(root, d)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(Path(root, lang)), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{Path(abs, lang), PathOf(abs, lang, "string")} {
		if b, err := os.ReadFile(p); err == nil {
			if err := os.WriteFile(filepath.Join(root, strings.TrimPrefix(p, abs)), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root, abs
}

// The Dart xmod generator writes two packages per fixture, for the same fixtures as pkg (a pkg n/a cell has no xmod fixture), with the
// sites below the fixture's directory.
func TestGenerateXmodDart(t *testing.T) {
	root, abs := xmodRoot(t, "dart")
	if err := GenerateXmod(root, "dart"); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "combos", "dart", "xmod", "fixtures")
	ents, err := os.ReadDir(base)
	if err != nil || len(ents) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	na, err := dartNA(abs)
	if err != nil {
		t.Fatal(err)
	}
	reps, err := readAllReps(abs, "dart")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, e := range ents {
		have[e.Name()] = true
	}
	for id := range reps {
		if want := na[id+"@pkg"] == ""; have[id] != want {
			t.Errorf("%s: xmod fixture present %v, want %v (its pkg cell is n/a: %v)", id, have[id], want, !want)
		}
	}
	dir := filepath.Join(base, "asexpression")
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for rel, want := range map[string][]string{
		"app/pubspec.yaml":     {"name: xmod_app", "xmod_lib: {path: ../lib}", "path: ../../../../../../harness/rt/dart"},
		"lib/pubspec.yaml":     {"name: xmod_lib", "path: ../../../../../../harness/rt/dart"},
		"app/fixture.dart":     {"import 'package:xmod_lib/carrier.dart' as carrier;", "p('app/fixture.dart:", "carrier.ctxXmodE("},
		"lib/lib/carrier.dart": {"p('lib/lib/carrier.dart:", "void ctxXmodE("},
		"app/main.dart":        {"fixtureFile: 'app/fixture.dart'", "extraFiles: ['lib/lib/carrier.dart']", "packageRoots: {'package:xmod_lib/': 'lib/lib/'}"},
		"combo.json":           {`"ctx": "xmod"`, `"site": "app/fixture.dart:`, `"callee": "lib/lib/carrier.dart:`, `"sink": "lib/lib/carrier.dart:`},
	} {
		for _, w := range want {
			if got := read(rel); !strings.Contains(got, w) {
				t.Errorf("%s: no %q in\n%s", rel, w, got)
			}
		}
	}
	for _, f := range []string{"fixture.dart", "main.dart", "carrier"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Errorf("%s is outside app/ and lib/", f)
		}
	}
}

// The generator does not touch the argument direction's tree.
func TestGenerateXmodDartLeavesOtherTrees(t *testing.T) {
	root, _ := xmodRoot(t, "dart")
	if err := GenerateXmod(root, "dart"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "combos", "dart", "fixtures")); err == nil {
		t.Error("gen-combos -dir xmod wrote combos/dart/fixtures")
	}
	if err := GenerateXmod(root, "zig"); err == nil {
		t.Error("a language with no xmod generator must say so")
	}
}

// flowIDs reads the ids of the flow rows of a truth directory with the ctx, by fixture: {"<fixture>": {"<flow id>", ...}} where the
// ctx suffix of the id is cut.
func flowIDs(t *testing.T, dir, ctx string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	files, _ := filepath.Glob(filepath.Join(dir, "*.flow.jsonl"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			var r struct{ Fixture, ID, Ctx string }
			if json.Unmarshal([]byte(l), &r) != nil || r.Ctx != ctx {
				continue
			}
			out[r.Fixture] = append(out[r.Fixture], strings.TrimSuffix(r.ID, "--"+ctx))
		}
	}
	return out
}

// xmod does not widen the representatives: the committed Dart xmod truth has a flow row for exactly each flow id the pkg truth has
// (a fixture whose pkg cell is n/a has none in either).
func TestDartXmodAgreesWithPkg(t *testing.T) {
	pkg := flowIDs(t, filepath.Join(repoRoot, "combos", "dart", "truth"), "pkg")
	xmod := flowIDs(t, filepath.Join(repoRoot, "combos", "dart", "xmod", "truth"), "xmod")
	if len(xmod) == 0 {
		t.Fatal("no committed xmod truth")
	}
	for id, want := range pkg {
		if got := xmod[id]; strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s: xmod rows %v, pkg rows %v", id, got, want)
		}
	}
	for id := range xmod {
		if pkg[id] == nil {
			t.Errorf("%s has xmod rows but no pkg rows", id)
		}
	}
}

// The committed combos/dart/xmod/fixtures are what the generator writes now.
func TestDartXmodFixturesAreCurrent(t *testing.T) {
	root, abs := xmodRoot(t, "dart")
	if err := GenerateXmod(root, "dart"); err != nil {
		t.Fatal(err)
	}
	n := 0
	err := filepath.WalkDir(filepath.Join(root, "combos", "dart", "xmod", "fixtures"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		got, _ := os.ReadFile(p)
		if want, err := os.ReadFile(filepath.Join(abs, rel)); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s differs from the committed file (run harness gen-combos -lang dart -dir xmod)", rel)
		}
		n++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	committed := 0
	filepath.WalkDir(filepath.Join(abs, "combos", "dart", "xmod", "fixtures"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			committed++
		}
		return nil
	})
	if n != committed {
		t.Errorf("the generator writes %d files, %d are committed", n, committed)
	}
}
