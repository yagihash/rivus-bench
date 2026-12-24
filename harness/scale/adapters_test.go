package scale

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// TestAdaptersRows: source 0 reaches the caller's function and source 1 the log functions, and each sink has one control,
// whatever -n is.
func TestAdaptersRows(t *testing.T) {
	want := []Reach{{Src: 0, Sink: 0}, {Src: 1, Sink: 0}, {Src: 1, Sink: 1}, {Src: 2, Sink: 1}}
	for _, n := range []int{3, 1000, adaptersMaxN} {
		for _, r := range shape(t, "adapters").Rows(n, "int") {
			at := Reach{Src: r.SrcID, Sink: r.SinkID}
			if !slices.Contains(want, at) || r.Flow != (r.SrcID == r.SinkID) {
				t.Errorf("n=%d: row %v flow %v", n, at, r.Flow)
			}
		}
		if got := len(shape(t, "adapters").Rows(n, "int")); got != len(want) {
			t.Errorf("n=%d: %d rows", n, got)
		}
	}
}

// TestAdaptersKnobs: the knobs and -place are refused outside their ranges and on shapes that do not take them.
func TestAdaptersKnobs(t *testing.T) {
	for _, c := range []struct {
		o    Options
		want string
	}{
		{Options{Shape: "adapters", N: 4, Knobs: KnobSet{"fields": 1}}, "-fields"},
		{Options{Shape: "adapters", N: adaptersMaxN, Knobs: KnobSet{"fields": 11}}, "-fields"},
		{Options{Shape: "adapters", N: adaptersMaxN + 1}, "-n"},
		{Options{Shape: "adapters", N: 4, Place: "lib"}, "-place"},
		{Options{Shape: "adapters", N: 4, Pkgs: 2}, "-pkgs"},
		{Options{Shape: "wrapdep", N: 4, Place: PlaceDep}, "-place"},
	} {
		c.o.Lang, c.o.Root = "go", repoRoot(t)
		if _, err := Generate(c.o); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: error %v, want one about %s", c.o, err, c.want)
		}
	}
}

// TestAdaptersForm: in each language and both placements, the library names no source or sink, the positions of the rows are
// those of a source and a sink, the meta says where the library is, and a second generation gives the same bytes.
func TestAdaptersForm(t *testing.T) {
	const cache = "pub-cache/hosted/example.invalid/adapterlib-1.0.0/"
	for lang, c := range map[string]struct {
		lib  map[string]string // the file of the library's classes, by -place
		dep  Dependency
		libs int // library_functions at -n 4, both lanes
	}{
		"go": {map[string]string{PlaceApp: "l0000.go", PlaceDep: "modcache/example.invalid/adapterlib@v1.0.0/l0000.go"},
			Dependency{Dir: "modcache", Kind: "module-cache"}, 8},
		"dart": {map[string]string{PlaceApp: "l0000.dart", PlaceDep: cache + "lib/src/l0000.dart"},
			Dependency{App: "app", Dir: "pub-cache", Kind: "pub-cache"}, 8},
		"rust": {map[string]string{PlaceApp: "adapterlib/l0000.rs", PlaceDep: "adapterlib/src/l0000.rs"},
			Dependency{Dir: "adapterlib", Kind: "crate"}, 8},
	} {
		ids := map[string][]string{}
		for _, place := range []string{PlaceApp, PlaceDep} {
			o := Options{Lang: lang, Shape: "adapters", N: 4, Place: place, Root: repoRoot(t)}
			p, err := GenerateChecked(o)
			if err != nil {
				t.Fatal(err)
			}
			again, err := GenerateChecked(o)
			if err != nil {
				t.Fatal(err)
			}
			files := map[string]string{}
			for i, s := range p.Sources {
				files[s.Name] = string(s.Text)
				if s.Name != again.Sources[i].Name || !bytes.Equal(s.Text, again.Sources[i].Text) {
					t.Errorf("%s -place %s: %s differs between two runs", lang, place, s.Name)
				}
				if strings.HasSuffix(s.Name, ".go") {
					if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
						t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
					}
				}
			}
			lib := files[c.lib[place]]
			if lib == "" || strings.Contains(lib, "source") || strings.Contains(lib, "sink") {
				t.Errorf("%s -place %s: the library names a source or a sink, or is missing:\n%s", lang, place, lib)
			}
			for _, f := range p.Flows {
				checkAt(t, files, f.Source, "source")
				checkAt(t, files, f.Sink, "sink")
				ids[place] = append(ids[place], f.ID)
			}
			m := p.Meta
			if m.Place != place {
				t.Errorf("%s: place %q, want %q", lang, m.Place, place)
			}
			switch {
			case place == PlaceApp && (m.Dependency != nil || m.Counts.LibFuncs != 0 || m.Counts.LibFiles != 0):
				t.Errorf("%s -place app: dependency %+v counts %+v", lang, m.Dependency, m.Counts)
			case place == PlaceDep && (m.Dependency == nil || *m.Dependency != c.dep || m.Counts.LibFuncs != c.libs || m.Counts.LibFiles == 0):
				t.Errorf("%s -place dep: dependency %+v counts %+v", lang, m.Dependency, m.Counts)
			}
		}
		if !slices.Equal(ids[PlaceApp], ids[PlaceDep]) {
			t.Errorf("%s: row ids differ between the placements: %v and %v", lang, ids[PlaceApp], ids[PlaceDep])
		}
	}
}

// adaptersTaken checks that the rows of the table are what running the program gives, in both placements: every kind of wrapper,
// with -rewrap and several files. The check must not write into the program's directory.
func adaptersTaken(t *testing.T, lang string) {
	t.Helper()
	for _, o := range []Options{{N: 3, Knobs: KnobSet{"fields": 2}}, {N: 8, PerFile: 3, Knobs: KnobSet{"rewrap": 5}, Place: PlaceDep}, {N: 8, PerFile: 3, Knobs: KnobSet{"rewrap": 5}}} {
		o.Lang, o.Shape, o.Root = lang, "adapters", repoRoot(t)
		p, err := Generate(o)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Errorf("-n %d -place %s: %v", o.N, o.Place, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "app", ".dart_tool")); !os.IsNotExist(err) {
			t.Errorf("-n %d: the check wrote into the program (%v)", o.N, err)
		}
	}
}

func TestAdaptersTableIsTaken(t *testing.T) {
	t.Run("go", func(t *testing.T) {
		needGo(t)
		adaptersTaken(t, "go")
	})
	t.Run("rust", func(t *testing.T) {
		rustEnvOK(t)
		adaptersTaken(t, "rust")
	})
}

// TestAdaptersDartTableIsTaken is named for the Dart job of CI (-run Dart).
func TestAdaptersDartTableIsTaken(t *testing.T) {
	testtool.Need(t, "dart")
	adaptersTaken(t, "dart")
}
