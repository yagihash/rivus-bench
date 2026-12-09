package combos

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// xmodRoot is a root that reads the repository's templates, truth and harness and has a combos/go of its own, so that the generator
// writes combos/go/xmod there and never in the committed tree.
func goXmodRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"templates", "truth", "harness", "go.mod"} {
		if err := os.Symlink(filepath.Join(abs, n), filepath.Join(root, n)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "combos", "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"reps.json", "reps-string.json"} {
		if err := os.Symlink(filepath.Join(abs, "combos", "go", n), filepath.Join(root, "combos", "go", n)); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

type recorded struct {
	Variants []struct {
		Ctx, Sink string
		Hops      []struct{ Edge, Site, Callee string }
	}
}

func readCombo(t *testing.T, dir string) recorded {
	t.Helper()
	var rec recorded
	b, err := os.ReadFile(filepath.Join(dir, "combo.json"))
	if err == nil {
		err = json.Unmarshal(b, &rec)
	}
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

// The fixtures of the xmod tree are those of `pkg` (a fixture whose pkg cell is n/a has none), laid out as app/ and lib/ with a go.mod
// each, and every position of combo.json is a path below the fixture's directory.
func TestGenerateGoXmod(t *testing.T) {
	root := goXmodRoot(t)
	if err := GenerateXmod(root, "go"); err != nil {
		t.Fatal(err)
	}
	pkgIDs, err := filepath.Glob(filepath.Join(repoRoot, "combos", "go", "fixtures", "*", "combo.json"))
	if err != nil || len(pkgIDs) == 0 {
		t.Fatalf("no committed fixtures: %v", err)
	}
	want := 0
	for _, p := range pkgIDs {
		id := filepath.Base(filepath.Dir(p))
		hasPkg := false
		for _, v := range readCombo(t, filepath.Dir(p)).Variants {
			hasPkg = hasPkg || v.Ctx == "pkg"
		}
		_, err := os.Stat(filepath.Join(root, "combos", "go", "xmod", "fixtures", id, "combo.json"))
		if hasPkg != (err == nil) {
			t.Errorf("%s: a pkg variant: %v, an xmod fixture: %v", id, hasPkg, err == nil)
		}
		if hasPkg {
			want++
		}
	}
	dir := filepath.Join(root, "combos", "go", "xmod", "fixtures")
	ents, _ := os.ReadDir(dir)
	got, work := 0, 0
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), "@xwork") {
			work++
		} else {
			got++
		}
	}
	if got != want || work == 0 || work > want {
		t.Errorf("%d xmod fixtures (want %d) and %d xwork ones", got, want, work)
	}
	fx := filepath.Join(dir, "arraytype")
	for _, f := range []string{"app/go.mod", "app/fixture.go", "app/main.go", "lib/go.mod", "lib/carrier/carrier.go", "combo.json"} {
		if _, err := os.Stat(filepath.Join(fx, f)); err != nil {
			t.Errorf("arraytype: %v", err)
		}
	}
	for _, f := range []string{"fixture.go", "main.go", "carrier"} {
		if _, err := os.Stat(filepath.Join(fx, f)); err == nil {
			t.Errorf("arraytype: %s is not in app/ or lib/", f)
		}
	}
	mod, _ := os.ReadFile(filepath.Join(fx, "app", "go.mod"))
	for _, s := range []string{"module xmodapp", "xmodlib => ../lib", "github.com/yagihash/rivus-bench => ../../../../../.."} {
		if !strings.Contains(string(mod), s) {
			t.Errorf("app/go.mod has no %q:\n%s", s, mod)
		}
	}
	rec := readCombo(t, fx)
	if len(rec.Variants) != 4 { // E and C of the int and the string representative
		t.Errorf("arraytype: %d variants", len(rec.Variants))
	}
	for _, v := range rec.Variants {
		if v.Ctx != "xmod" || len(v.Hops) != 1 || v.Hops[0].Edge != "arg-param" {
			t.Errorf("variant %+v: want one arg-param hop in xmod", v)
		}
		for _, p := range []string{v.Sink, v.Hops[0].Site, v.Hops[0].Callee} {
			if !strings.HasPrefix(p, "app/") && !strings.HasPrefix(p, "lib/") {
				t.Errorf("%q does not begin with app/ or lib/", p)
			}
		}
		if !strings.HasPrefix(v.Hops[0].Site, "app/fixture.go:") || !strings.HasPrefix(v.Hops[0].Callee, "lib/carrier/carrier.go:") {
			t.Errorf("the call is %s -> %s, want app/fixture.go -> lib/carrier/carrier.go", v.Hops[0].Site, v.Hops[0].Callee)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "combos", "go", "fixtures")); err == nil {
		t.Error("the xmod generator wrote combos/go/fixtures")
	}
}

// A generated fixture builds as its own module (-C app, nothing fetched, no go.sum) and its lib is a module of its own.
func TestGoXmodFixtureBuilds(t *testing.T) {
	root := goXmodRoot(t)
	if err := GenerateXmod(root, "go"); err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(root, "combos", "go", "xmod", "fixtures", "arraytype", "app")
	cmd := exec.Command("go", "build", "-buildvcs=false", "-C", app, "-mod=readonly", "-o", filepath.Join(t.TempDir(), "app"), ".")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOFLAGS=")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, b)
	}
	if _, err := os.Stat(filepath.Join(app, "go.sum")); err == nil {
		t.Error("the build wrote a go.sum")
	}
}

// The base generator does not take the xmod template for a context of its own.
func TestGoXmodNotABaseContext(t *testing.T) {
	for _, c := range TemplateContexts(repoRoot, "go") {
		if IsXmod(c) {
			t.Errorf("%s is a context of combos/go/fixtures", c)
		}
	}
}

// The xwork fixture of a fixture with an E representative is a sibling directory <id>@xwork: its app/go.mod has no replace, a go.work
// joins app, lib and the runtime, and it has the E variants only. It builds in workspace mode. A fixture with no E has none.
func TestGenerateXwork(t *testing.T) {
	root := goXmodRoot(t)
	if err := GenerateXmod(root, "go"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "combos", "go", "xmod", "fixtures")
	fx := filepath.Join(dir, "arraytype@xwork")
	mod, err := os.ReadFile(filepath.Join(fx, "app", "go.mod"))
	if err != nil || strings.Contains(string(mod), "replace") {
		t.Errorf("app/go.mod of xwork: %v\n%s", err, mod)
	}
	if work, err := os.ReadFile(filepath.Join(fx, "go.work")); err != nil || !strings.Contains(string(work), "./lib") {
		t.Errorf("go.work: %v\n%s", err, work)
	}
	rec := readCombo(t, fx)
	if len(rec.Variants) != 2 { // E of the int and of the string representative
		t.Errorf("arraytype@xwork: %d variants", len(rec.Variants))
	}
	for _, v := range rec.Variants {
		if v.Ctx != "xwork" || !strings.HasPrefix(v.Hops[0].Callee, "lib/carrier/carrier.go:") || !strings.Contains(v.Hops[0].Callee, "CtxXwork") {
			t.Errorf("variant %+v", v)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "binaryexpr--bang-eq@xwork")); err == nil { // I and C representatives only
		t.Error("binaryexpr--bang-eq has no E representative but has an xwork fixture")
	}
	cmd := exec.Command("go", "build", "-buildvcs=false", "-C", filepath.Join(fx, "app"), "-mod=readonly", "-o", filepath.Join(t.TempDir(), "app"), ".")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOFLAGS=", "GOWORK="+filepath.Join(fx, "go.work"))
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, b)
	}
}
