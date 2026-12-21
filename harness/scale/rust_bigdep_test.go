package scale

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func rustBigdepProgram(t *testing.T, n, api int, typ string) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "rust", Shape: "bigdep", N: n, API: api, PerFile: 40, Types: typ, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustBigdepLibrary: the library has the functions and types the meta counts, the names of Families in each block, and never
// mentions source, sink or the application.
func TestRustBigdepLibrary(t *testing.T) {
	fn := regexp.MustCompile(`(?m)^pub fn (\w+)[(<]`)
	for _, c := range []struct{ n, api int }{{3, 0}, {12, 0}, {75, 0}, {75, 30}} {
		p := rustBigdepProgram(t, c.n, c.api, "both")
		types, all := 0, 0
		var names []string
		for _, s := range p.Sources {
			if strings.HasPrefix(s.Name, "biglib/") {
				all++
			}
			if !strings.HasPrefix(s.Name, "biglib/src/l") {
				continue
			}
			if re := regexp.MustCompile(`(?i)source|sink|scalebench|bench::`); re.Match(s.Text) {
				t.Errorf("%s mentions the application: %s", s.Name, re.Find(s.Text))
			}
			text := string(s.Text)
			types += strings.Count(text, "\npub struct ") + strings.Count(text, "\npub trait ")
			for _, m := range fn.FindAllStringSubmatch(text, -1) {
				names = append(names, m[1])
			}
		}
		m := p.Meta.API
		if m == 0 {
			m = DefaultAPI(c.n)
		}
		if want := c.n - m + 2*m; len(names) != want { // both lanes: the filler and two variants of each API function
			t.Errorf("n=%d: %d library functions, want %d", c.n, len(names), want)
		}
		if want := FillerTypes(c.n - m); types != want {
			t.Errorf("n=%d: %d library types, want %d", c.n, types, want)
		}
		for f := 0; f < c.n-m; f++ {
			g := f / 8
			if want := Families[g%4].Funcs[f%8] + strconv.Itoa(g); names[f] != want {
				t.Fatalf("n=%d filler %d: %s, want %s", c.n, f, names[f], want)
			}
		}
		if got := p.Meta.Counts; got.LibFiles != all || got.Functions != c.n-m+4*m {
			t.Errorf("n=%d: counts %+v", c.n, got)
		}
	}
}

// TestRustBigdepBuilds generates N = 2000 (and a small one with an option), builds and runs it and checks its truth.
func TestRustBigdepBuilds(t *testing.T) {
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc is not on PATH")
	}
	for _, c := range []struct {
		n, api int
		typ    string
	}{{2000, 0, "both"}, {75, 30, "string"}} {
		dir := filepath.Join(t.TempDir(), "p")
		p := rustBigdepProgram(t, c.n, c.api, c.typ)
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

// TestRustBigdepCargo: the user's path, `cargo build --offline` of a copy of the program, builds the path crate and the application.
func TestRustBigdepCargo(t *testing.T) {
	if _, err := exec.LookPath("cargo"); err != nil {
		t.Skip("cargo is not on PATH")
	}
	dir := filepath.Join(t.TempDir(), "p")
	if err := WriteDir(dir, rustBigdepProgram(t, 3, 0, "both")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("cargo", "build", "--offline")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "CARGO_TARGET_DIR="+t.TempDir())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cargo build --offline: %v\n%s", err, out)
	}
}
