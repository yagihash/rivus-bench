package combos

import (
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
	if err := GenerateXmod(root, "go"); err == nil {
		t.Error("Go has no xmod generator yet, and must say so")
	}
}
