package scale

import (
	"fmt"
	"go/format"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func bigdepProgram(t *testing.T, n, api int, typ string) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "go", Shape: "bigdep", N: n, API: api, PerFile: 40, Types: typ, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoBigdepLibrary: the library is gofmt text, has the functions and types the meta counts, the names of Families in each
// block, and never mentions source, sink or the application.
func TestGoBigdepLibrary(t *testing.T) {
	for _, c := range []struct{ n, api int }{{3, 0}, {12, 0}, {75, 0}, {75, 30}} {
		p := bigdepProgram(t, c.n, c.api, "both")
		funcs, types, lib := 0, 0, 0
		var names []string
		for _, s := range p.Sources {
			if !strings.HasPrefix(s.Name, "biglib/") || !strings.HasSuffix(s.Name, ".go") {
				continue
			}
			lib++
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not in gofmt form: %v", s.Name, err)
			}
			if re := regexp.MustCompile(`(?i)source|sink|scalebench`); re.Match(s.Text) {
				t.Errorf("%s mentions the application: %s", s.Name, re.Find(s.Text))
			}
			funcs += strings.Count(string(s.Text), "\nfunc ")
			types += strings.Count(string(s.Text), "\ntype ")
			for _, m := range regexp.MustCompile(`\nfunc (\w+)\(`).FindAllStringSubmatch(string(s.Text), -1) {
				names = append(names, m[1])
			}
		}
		m := p.Meta.API
		if m == 0 {
			m = DefaultAPI(c.n)
		}
		if want := c.n - m + 2*m; funcs != want { // both lanes: the filler and two variants of each API function
			t.Errorf("n=%d: %d library functions, want %d", c.n, funcs, want)
		}
		if want := FillerTypes(c.n - m); types != want {
			t.Errorf("n=%d: %d library types, want %d", c.n, types, want)
		}
		for f := 0; f < c.n-m; f++ { // filler function f is the f%8-th function of block f/8
			g := f / 8
			want := strings.ToUpper(Families[g%4].Funcs[f%8][:1]) + Families[g%4].Funcs[f%8][1:] + fmt.Sprint(g)
			if names[f] != want {
				t.Fatalf("n=%d filler %d: %s, want %s", c.n, f, names[f], want)
			}
		}
		if got := p.Meta.Counts; got.LibFiles != lib+1 || got.Functions != c.n-m+4*m {
			t.Errorf("n=%d: counts %+v", c.n, got)
		}
	}
}

// TestGoBigdepBuilds generates N = 2000 (and a small one with an option), builds and runs it and checks its truth.
func TestGoBigdepBuilds(t *testing.T) {
	for _, c := range []struct {
		n, api int
		typ    string
	}{{2000, 0, "both"}, {75, 30, "string"}} {
		dir := filepath.Join(t.TempDir(), "p")
		p := bigdepProgram(t, c.n, c.api, c.typ)
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := WriteDir(dir, p); err != nil { // idempotent: a second write settles in the same state
			t.Fatal(err)
		}
		if err := checkUnwritten(t, dir); err != nil {
			t.Fatalf("n=%d: %v", c.n, err)
		}
	}
}

// TestGoBigdepRowsAreComplete: the application holds every source and sink, in its own files.
func TestGoBigdepRowsAreComplete(t *testing.T) {
	p := bigdepProgram(t, 75, 30, "both")
	for _, f := range p.Flows {
		if !strings.HasPrefix(f.Source, "u0") || !strings.HasPrefix(f.Sink, "u0") {
			t.Errorf("%s: positions %s %s are not in the application", f.ID, f.Source, f.Sink)
		}
	}
}
