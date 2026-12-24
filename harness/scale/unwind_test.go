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

// TestUnwindRows: with the throw, the catch carries the attribute and the root's name; without it only the code after it does, and
// every source and sink still has a row. The rows do not grow with -n.
func TestUnwindRows(t *testing.T) {
	for _, c := range []struct {
		throw bool
		pos   []Reach
		ctl   []Reach
	}{
		{true, []Reach{{Src: 1, Sink: 0}, {Src: 0, Sink: 1}, {Src: 0, Sink: 2}}, []Reach{{Src: 2, Sink: 0}, {Src: 1, Sink: 1}, {Src: 1, Sink: 2}}},
		{false, []Reach{{Src: 0, Sink: 2}}, []Reach{{Src: 1, Sink: 0}, {Src: 1, Sink: 1}, {Src: 1, Sink: 2}, {Src: 2, Sink: 2}}},
	} {
		for _, n := range []int{3, unwindMaxN} {
			var pos, ctl []Reach
			for _, r := range shape(t, "unwind").WithThrow(c.throw).Rows(n, "int") {
				if at := (Reach{Src: r.SrcID, Sink: r.SinkID}); r.Flow {
					pos = append(pos, at)
				} else {
					ctl = append(ctl, at)
				}
			}
			if !slices.Equal(pos, c.pos) || !slices.Equal(ctl, c.ctl) {
				t.Errorf("throw %v n=%d: positives %v controls %v", c.throw, n, pos, ctl)
			}
		}
	}
}

// TestUnwindKnobs: the size flags, -throw and -place are refused outside their ranges and on shapes that do not take them.
func TestUnwindKnobs(t *testing.T) {
	for _, c := range []struct {
		o    Options
		want string
	}{
		{Options{Shape: "unwind", N: unwindMaxN + 1}, "-n"},
		{Options{Shape: "unwind", N: 4, Knobs: KnobSet{"siblings": 0}}, "-siblings"},
		{Options{Shape: "unwind", N: unwindMaxN, Knobs: KnobSet{"siblings": 101}}, "-siblings"},
		{Options{Shape: "unwind", N: 4, Throw: "maybe"}, "-throw"},
		{Options{Shape: "adapters", N: 4, Throw: ThrowNo}, "-throw"},
		{Options{Shape: "adapters", N: 4, Knobs: KnobSet{"siblings": 2}}, "-siblings"},
		{Options{Shape: "unwind", N: 4, Pkgs: 2}, "-pkgs"},
		{Options{Shape: "unwind", N: 4, Lang: "rust"}, "shape unwind is Go and Dart only"},
	} {
		if c.o.Lang == "" {
			c.o.Lang = "go"
		}
		c.o.Root = repoRoot(t)
		if _, err := Generate(c.o); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: error %v, want one about %s", c.o, err, c.want)
		}
	}
}

// TestUnwindForm: in each language, both placements and both -throw, the library names no source or sink, the positions of the rows
// are those of a source and a sink, the meta says what was generated, and a second generation gives the same bytes.
func TestUnwindForm(t *testing.T) {
	const cache = "pub-cache/hosted/example.invalid/unwindlib-1.0.0/"
	for lang, c := range map[string]struct {
		lib   map[string]string // the file of the library, by -place
		dep   Dependency
		throw string // the statement that -throw no drops
	}{
		"go": {map[string]string{PlaceApp: "l0000.go", PlaceDep: "modcache/example.invalid/unwindlib@v1.0.0/l0000.go"},
			Dependency{Dir: "modcache", Kind: "module-cache"}, "panic("},
		"dart": {map[string]string{PlaceApp: "l0000.dart", PlaceDep: cache + "lib/src/l0000.dart"},
			Dependency{App: "app", Dir: "pub-cache", Kind: "pub-cache"}, "throw "},
	} {
		ids := map[string][]string{} // by -throw
		for _, place := range []string{PlaceApp, PlaceDep} {
			libs := map[string]string{}
			for _, throw := range []string{ThrowYes, ThrowNo} {
				o := Options{Lang: lang, Shape: "unwind", N: 4, Place: place, Throw: throw, Root: repoRoot(t)}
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
						t.Errorf("%s: %s differs between two runs", lang, s.Name)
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
				libs[throw] = lib
				var got []string
				for _, f := range p.Flows {
					checkAt(t, files, f.Source, "source")
					checkAt(t, files, f.Sink, "sink")
					got = append(got, f.ID)
				}
				if ids[throw] != nil && !slices.Equal(ids[throw], got) {
					t.Errorf("%s -throw %s: row ids differ between the placements: %v and %v", lang, throw, ids[throw], got)
				}
				ids[throw] = got
				m := p.Meta
				if m.Place != place || m.Throw != throw || m.Siblings != 3 || m.MaxN != unwindMaxN {
					t.Errorf("%s: meta %+v", lang, m)
				}
				switch {
				case place == PlaceApp && (m.Dependency != nil || m.Counts.LibFuncs != 0 || m.Counts.LibFiles != 0):
					t.Errorf("%s -place app: dependency %+v counts %+v", lang, m.Dependency, m.Counts)
				case place == PlaceDep && (m.Dependency == nil || *m.Dependency != c.dep || m.Counts.LibFuncs != 14 || m.Counts.LibFiles == 0):
					t.Errorf("%s -place dep: dependency %+v counts %+v", lang, m.Dependency, m.Counts)
				}
			}
			// the two -throw differ in the one statement, once per lane
			var kept []string
			for _, line := range strings.Split(libs[ThrowYes], "\n") {
				if !strings.Contains(line, c.throw) {
					kept = append(kept, line)
				}
			}
			if strings.Join(kept, "\n") != libs[ThrowNo] || strings.Count(libs[ThrowYes], c.throw) != 2 {
				t.Errorf("%s -place %s: -throw no differs in more than the throw", lang, place)
			}
		}
	}
}

// unwindTaken checks that the rows of the table are what running the program gives: both placements, both -throw, one and several
// elements a level, several files. The check must not write into the program's directory.
func unwindTaken(t *testing.T, lang string) {
	t.Helper()
	for _, o := range []Options{
		{N: 3, Knobs: KnobSet{"siblings": 1}},
		{N: 8, PerFile: 3, Place: PlaceDep},
		{N: 8, PerFile: 3, Throw: ThrowNo, Knobs: KnobSet{"siblings": 5}},
		{N: 8, PerFile: 3, Throw: ThrowNo, Place: PlaceDep},
	} {
		o.Lang, o.Shape, o.Root = lang, "unwind", repoRoot(t)
		p, err := Generate(o)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Errorf("%+v: %v", o, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "app", ".dart_tool")); !os.IsNotExist(err) {
			t.Errorf("%+v: the check wrote into the program (%v)", o, err)
		}
	}
}

func TestUnwindTableIsTaken(t *testing.T) {
	needGo(t)
	unwindTaken(t, "go")
}

// TestUnwindDartTableIsTaken is named for the Dart job of CI (-run Dart).
func TestUnwindDartTableIsTaken(t *testing.T) {
	testtool.Need(t, "dart")
	unwindTaken(t, "dart")
}
