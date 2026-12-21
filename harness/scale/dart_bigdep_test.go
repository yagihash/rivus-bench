package scale

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func dartBigdepProgram(t *testing.T, n, api int, typ string) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "dart", Shape: "bigdep", N: n, API: api, PerFile: 40, Types: typ, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartBigdepLibrary: the library has the functions and types the meta counts, the names of Families in each block, and never
// mentions source, sink or the application.
func TestDartBigdepLibrary(t *testing.T) {
	fn := regexp.MustCompile(`(?m)^(?:\([^)]*\)|[\w<>?]+) (\w+)\(`)
	for _, c := range []struct{ n, api int }{{3, 0}, {12, 0}, {75, 0}, {75, 30}} {
		p := dartBigdepProgram(t, c.n, c.api, "both")
		funcs, types, all := 0, 0, 0
		var names []string
		for _, s := range p.Sources {
			if strings.HasPrefix(s.Name, "biglib/") {
				all++
			}
			if !strings.HasPrefix(s.Name, "biglib/lib/src/") {
				continue
			}
			if re := regexp.MustCompile(`(?i)source|sink|scalebench`); re.Match(s.Text) {
				t.Errorf("%s mentions the application: %s", s.Name, re.Find(s.Text))
			}
			text := string(s.Text)
			types += strings.Count(text, "\nclass ") + strings.Count(text, "\nabstract class ")
			for _, m := range fn.FindAllStringSubmatch(text, -1) {
				names = append(names, m[1])
			}
		}
		funcs = len(names)
		m := p.Meta.API
		if m == 0 {
			m = DefaultAPI(c.n)
		}
		if want := c.n - m + 2*m; funcs != want {
			t.Errorf("n=%d: %d library functions, want %d", c.n, funcs, want)
		}
		if want := FillerTypes(c.n - m); types != want {
			t.Errorf("n=%d: %d library types, want %d", c.n, types, want)
		}
		for f := 0; f < c.n-m; f++ {
			g := f / 8
			want := Families[g%4].Funcs[f%8] + strconv.Itoa(g)
			if names[f] != want {
				t.Fatalf("n=%d filler %d: %s, want %s", c.n, f, names[f], want)
			}
		}
		if got := p.Meta.Counts; got.LibFiles != all || got.Functions != c.n-m+4*m {
			t.Errorf("n=%d: counts %+v", c.n, got)
		}
	}
}

// TestDartBigdepBuilds generates N = 2000 (and a small one with an option), builds and runs it and checks its truth.
func TestDartBigdepBuilds(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	for _, c := range []struct {
		n, api int
		typ    string
	}{{2000, 0, "both"}, {75, 30, "string"}} {
		dir := filepath.Join(t.TempDir(), "p")
		p := dartBigdepProgram(t, c.n, c.api, c.typ)
		for i := 0; i < 2; i++ { // idempotent: a second write settles in the same state
			if err := WriteDir(dir, p); err != nil {
				t.Fatal(err)
			}
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("n=%d: %v", c.n, err)
		}
	}
}

// TestDartBigdepPubGet: the user's path, `dart pub get --offline` in a copy of the program, resolves the path package and the
// program compiles with the package config it makes.
func TestDartBigdepPubGet(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	dir := filepath.Join(t.TempDir(), "p")
	if err := WriteDir(dir, dartBigdepProgram(t, 3, 0, "both")); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"pub", "get", "--offline"}, {"compile", "kernel", "-o", filepath.Join(t.TempDir(), "x.dill"), "bench.dart"}} {
		cmd := exec.Command("dart", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("dart %v: %v\n%s", args, err, out)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "pubspec.lock")); err != nil {
		t.Error(err)
	}
}
