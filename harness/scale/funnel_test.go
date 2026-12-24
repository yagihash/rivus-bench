package scale

import (
	"bytes"
	"go/format"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// TestFunnelRows: sources 0 and 1 reach the sinks of sites 0 and N-1, each sink has one control, and the rows do not grow with a
// size.
func TestFunnelRows(t *testing.T) {
	want := []Reach{{Src: 0, Sink: 0}, {Src: 1, Sink: 0}, {Src: 1, Sink: 1}, {Src: 2, Sink: 1}}
	for _, n := range []int{3, 1000, MaxN} {
		rows := shape(t, "funnel").WithKnobs(KnobSet{"levels": 7}).Rows(n, "int")
		if len(rows) != len(want) {
			t.Errorf("n=%d: %d rows", n, len(rows))
		}
		for _, r := range rows {
			at := Reach{Src: r.SrcID, Sink: r.SinkID}
			if !slices.Contains(want, at) || r.Flow != (r.SrcID == r.SinkID) {
				t.Errorf("n=%d: row %v flow %v", n, at, r.Flow)
			}
		}
	}
}

// TestFunnelKnobs: -captures and -levels are refused outside their ranges, on their own and times -n, and -captures on other
// shapes.
func TestFunnelKnobs(t *testing.T) {
	for _, c := range []struct {
		o    Options
		want string
	}{
		{Options{Shape: "funnel", N: 4, Knobs: KnobSet{"captures": 0}}, "-captures"},
		{Options{Shape: "funnel", N: 4, Knobs: KnobSet{"captures": 257}}, "-captures"},
		{Options{Shape: "funnel", N: MaxN, Knobs: KnobSet{"captures": 5}}, "-captures"},
		{Options{Shape: "funnel", N: 4, Knobs: KnobSet{"levels": 1001}}, "-levels"},
		{Options{Shape: "funnel", N: 4, Pkgs: 2}, "-pkgs"},
		{Options{Shape: "closure", N: 4, Knobs: KnobSet{"captures": 2}}, "-captures"},
	} {
		c.o.Lang, c.o.Root = "go", repoRoot(t)
		if _, err := Generate(c.o); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: error %v, want one about %s", c.o, err, c.want)
		}
	}
}

// TestFunnelForm: in each language and both placements, the library names no source or sink, the positions of the rows are
// those of a source and a sink, the meta says where the library is, and a second generation gives the same bytes.
func TestFunnelForm(t *testing.T) {
	const cache = "pub-cache/hosted/example.invalid/funnellib-1.0.0/"
	for lang, c := range map[string]struct {
		lib  map[string]string // the file of the library's classes, by -place
		dep  Dependency
		libs int // library_functions at -levels 3, both lanes
	}{
		"go": {map[string]string{PlaceApp: "l0000.go", PlaceDep: "modcache/example.invalid/funnellib@v1.0.0/l0000.go"},
			Dependency{Dir: "modcache", Kind: "module-cache"}, 8},
		"dart": {map[string]string{PlaceApp: "funnellib.dart", PlaceDep: cache + "lib/funnellib.dart"},
			Dependency{App: "app", Dir: "pub-cache", Kind: "pub-cache"}, 8},
		"rust": {map[string]string{PlaceApp: "funnellib/l0000.rs", PlaceDep: "funnellib/src/l0000.rs"},
			Dependency{Dir: "funnellib", Kind: "crate"}, 8},
	} {
		ids := map[string][]string{}
		for _, place := range []string{PlaceApp, PlaceDep} {
			o := Options{Lang: lang, Shape: "funnel", N: 4, Place: place, Knobs: KnobSet{"levels": 3}, Root: repoRoot(t)}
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

// funnelTaken checks that the rows of the table are what running the program gives: one variable per closure, several levels, and
// several files in both placements. The check must not write into the program's directory.
func funnelTaken(t *testing.T, lang string) {
	t.Helper()
	for _, o := range []Options{
		{N: 3, Knobs: KnobSet{"captures": 1}},
		{N: 8, PerFile: 3, Knobs: KnobSet{"levels": 3}},
		{N: 8, PerFile: 3, Knobs: KnobSet{"captures": 2, "levels": 3}, Place: PlaceDep},
	} {
		o.Lang, o.Shape, o.Root = lang, "funnel", repoRoot(t)
		p, err := Generate(o)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := checkUnwritten(t, dir); err != nil {
			t.Errorf("-n %d -place %s %v: %v", o.N, o.Place, o.Knobs, err)
		}
	}
}

func TestFunnelTableIsTaken(t *testing.T) {
	t.Run("go", func(t *testing.T) {
		needGo(t)
		funnelTaken(t, "go")
	})
	t.Run("rust", func(t *testing.T) {
		rustEnvOK(t)
		funnelTaken(t, "rust")
	})
}

// TestFunnelDartTableIsTaken is named for the Dart job of CI (-run Dart).
func TestFunnelDartTableIsTaken(t *testing.T) {
	testtool.Need(t, "dart")
	funnelTaken(t, "dart")
}
