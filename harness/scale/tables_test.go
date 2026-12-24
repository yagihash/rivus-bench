package scale

import (
	"bytes"
	"go/format"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// TestTablesRows: sources 0, 1 and 2 reach the sinks of the same number, and each sink has one control, whatever -n is.
func TestTablesRows(t *testing.T) {
	want := []Reach{{Src: 0, Sink: 0}, {Src: 1, Sink: 0}, {Src: 1, Sink: 1}, {Src: 2, Sink: 1}, {Src: 2, Sink: 2}, {Src: 3, Sink: 2}}
	for _, n := range []int{3, 1000, tablesMaxN} {
		var got []Reach
		for _, r := range shape(t, "tables").Rows(n, "int") {
			got = append(got, Reach{Src: r.SrcID, Sink: r.SinkID})
			if r.Flow != (r.SrcID == r.SinkID) {
				t.Errorf("n=%d: row %d-%d flow %v", n, r.SrcID, r.SinkID, r.Flow)
			}
		}
		slices.SortFunc(got, func(a, b Reach) int { return 10*(a.Sink-b.Sink) + a.Src - b.Src })
		if !slices.Equal(got, want) {
			t.Errorf("n=%d: rows %v", n, got)
		}
	}
}

// TestTablesKnobs: the knobs are refused outside their ranges and on shapes that do not take them.
func TestTablesKnobs(t *testing.T) {
	for _, c := range []struct {
		o    Options
		want string
	}{
		{Options{Shape: "tables", N: 3, Knobs: KnobSet{"fields": 0}}, "-fields"},
		{Options{Shape: "tables", N: tablesMaxN, Knobs: KnobSet{"fields": 5}}, "-fields"},
		{Options{Shape: "tables", N: 3, Knobs: KnobSet{"hooks": 0}}, "-hooks"},
		{Options{Shape: "tables", N: 3, Knobs: KnobSet{"preds": 1001}}, "-preds"},
		{Options{Shape: "tables", N: tablesMaxN + 1}, "-n"},
		{Options{Shape: "tables", N: 3, Pkgs: 2}, "-pkgs"},
		{Options{Shape: "adapters", N: 3, Knobs: KnobSet{"hooks": 2}}, "-hooks"},
		{Options{Shape: "hooks", N: 3, Knobs: KnobSet{"preds": 2}}, "-preds"},
	} {
		c.o.Lang, c.o.Root = "go", repoRoot(t)
		if _, err := Generate(c.o); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: error %v, want one about %s", c.o, err, c.want)
		}
	}
}

// TestTablesForm: in each language and both placements, the library names no source or sink, the positions of the rows are those
// of a source and a sink, the meta says the knobs and where the library is, and a second generation gives the same bytes.
func TestTablesForm(t *testing.T) {
	const cache = "pub-cache/hosted/example.invalid/tablelib-1.0.0/"
	for lang, c := range map[string]struct {
		lib map[string]string // the library's runtime file, by -place
		dep Dependency
	}{
		"go": {map[string]string{PlaceApp: "l0000.go", PlaceDep: "modcache/example.invalid/tablelib@v1.0.0/l0000.go"},
			Dependency{Dir: "modcache", Kind: "module-cache"}},
		"dart": {map[string]string{PlaceApp: "l0000.dart", PlaceDep: cache + "lib/src/l0000.dart"},
			Dependency{App: "app", Dir: "pub-cache", Kind: "pub-cache"}},
		"rust": {map[string]string{PlaceApp: "tablelib/l0000.rs", PlaceDep: "tablelib/src/l0000.rs"},
			Dependency{Dir: "tablelib", Kind: "crate"}},
	} {
		ids := map[string][]string{}
		for _, place := range []string{PlaceApp, PlaceDep} {
			o := Options{Lang: lang, Shape: "tables", N: 4, PerFile: 3, Place: place, Root: repoRoot(t)}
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
			if m.Place != place || m.Fields != 4 || m.Hooks != 2 || m.Preds != 2 {
				t.Errorf("%s -place %s: place %q fields %d hooks %d preds %d", lang, place, m.Place, m.Fields, m.Hooks, m.Preds)
			}
			switch {
			case place == PlaceApp && (m.Dependency != nil || m.Counts.LibFuncs != 0 || m.Counts.LibFiles != 0):
				t.Errorf("%s -place app: dependency %+v counts %+v", lang, m.Dependency, m.Counts)
			case place == PlaceDep && (m.Dependency == nil || *m.Dependency != c.dep || m.Counts.LibFuncs != 2*tableLibFuncs(4, 4) || m.Counts.LibFiles == 0):
				t.Errorf("%s -place dep: dependency %+v counts %+v", lang, m.Dependency, m.Counts)
			}
		}
		if !slices.Equal(ids[PlaceApp], ids[PlaceDep]) {
			t.Errorf("%s: row ids differ between the placements: %v and %v", lang, ids[PlaceApp], ids[PlaceDep])
		}
	}
}

// tablesTaken checks that the rows of the table are what running the program gives: with one column, where source 3 is in another
// table, and with several columns, hooks and predicates over several files. The check must not write into the program's directory.
func tablesTaken(t *testing.T, lang string) {
	t.Helper()
	for _, o := range []Options{
		{N: 3, Knobs: KnobSet{"fields": 1, "hooks": 1, "preds": 1}},
		{N: 7, PerFile: 3, Knobs: KnobSet{"fields": 3, "hooks": 5, "preds": 4}, Place: PlaceDep},
	} {
		o.Lang, o.Shape, o.Root = lang, "tables", repoRoot(t)
		p, err := Generate(o)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := checkUnwritten(t, dir); err != nil {
			t.Errorf("-n %d -place %s: %v", o.N, o.Place, err)
		}
	}
}

func TestTablesTableIsTaken(t *testing.T) {
	t.Run("go", func(t *testing.T) {
		needGo(t)
		tablesTaken(t, "go")
	})
	t.Run("rust", func(t *testing.T) {
		rustEnvOK(t)
		tablesTaken(t, "rust")
	})
}

// TestTablesDartTableIsTaken is named for the Dart job of CI (-run Dart).
func TestTablesDartTableIsTaken(t *testing.T) {
	testtool.Need(t, "dart")
	tablesTaken(t, "dart")
}
