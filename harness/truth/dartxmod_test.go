package truth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/combos"
)

// dartXmodRoot is a root that links the repository's templates, harness, grammar, fixtures and truth, with the xmod fixtures of the
// representative id generated into combos/dart/xmod/fixtures (and nothing else of combos/).
func dartXmodRoot(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	abs, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, d := range []string{"templates", "harness", "grammar", "fixtures", "truth"} {
		if err := os.Symlink(filepath.Join(abs, d), filepath.Join(root, d)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "combos", "dart"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"reps.json", "reps-string.json"} {
		if b, err := os.ReadFile(filepath.Join(abs, "combos", "dart", f)); err == nil {
			if err := os.WriteFile(filepath.Join(root, "combos", "dart", f), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := combos.GenerateXmod(root, "dart"); err != nil {
		t.Fatal(err)
	}
	return root
}

// A generated xmod fixture takes: its sites and callees are paths below the fixture's directory (app/ and lib/), the frames of
// package:xmod_lib are the file lib/lib/carrier.dart, and the take is deterministic.
func TestTakeDartXmod(t *testing.T) {
	root := dartXmodRoot(t)
	l, err := ComboXmodLang(DartLang)
	if err != nil {
		t.Fatal(err)
	}
	take := func() map[string][]byte {
		files, err := TakeCombosXmod(root, l, TakeOptions{Only: []string{"asexpression"}})
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	files := take()
	if err := Same(files, take()); err != nil {
		t.Error(err)
	}
	flow, calls := string(files["asexpression.flow.jsonl"]), string(files["asexpression.calls.jsonl"])
	for _, w := range []string{`"combo":"dart-asexpression@xmod"`, `"ctx":"xmod"`, `"id":"cast--xmod"`, `"sink":"lib/lib/carrier.dart:`, `"source":"app/fixture.dart:`, `"edge":"arg-param"`} {
		if !strings.Contains(flow, w) {
			t.Errorf("flow lines lack %s:\n%s", w, flow)
		}
	}
	for _, w := range []string{`"callee":"lib/lib/carrier.dart:3:6 ctxXmodE"`, `"site":"app/fixture.dart:14:11"`, `"combo":"dart-asexpression@xmod"`} {
		if !strings.Contains(calls, w) {
			t.Errorf("calls lines lack %s:\n%s", w, calls)
		}
	}
	if err := WriteCombosXmod(root, "dart", files); err != nil {
		t.Fatal(err)
	}
	if errs := CheckComboXmodFiles(root, "dart"); len(errs) > 0 {
		t.Errorf("check of the written files: %v", errs)
	}
}

// The pubspecs of a generated fixture are good ones: `dart pub get --offline` resolves app/ (xmod_lib by path, and the runtime package).
func TestDartXmodPubGet(t *testing.T) {
	root := dartXmodRoot(t)
	cmd := exec.Command("dart", "pub", "get", "--offline")
	cmd.Dir = filepath.Join(root, "combos", "dart", "xmod", "fixtures", "asexpression", "app")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get --offline: %v\n%s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(cmd.Dir, ".dart_tool", "package_config.json"))
	if err != nil || !strings.Contains(string(b), `"xmod_lib"`) || !strings.Contains(string(b), `"rivus_bench_rt"`) {
		t.Errorf("package_config.json: %v\n%s", err, b)
	}
}
