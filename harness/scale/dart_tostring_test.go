package scale

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func dartTostringProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "tostring", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartTostringProgram: the classes, a place, a bucket, a bucket in part functions, the imports of the sites files and the
// driver; every row points at its tokens.
func TestDartTostringProgram(t *testing.T) {
	p := dartTostringProgram(t, Options{N: 7, PerFile: 7, Knobs: KnobSet{"places": 750}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, parts := range map[string][]string{
		"u0000.dart": {"class C0 {\n  C0(this.v);\n  int v;\n\n  @override\n  int get hashCode => v;\n}",
			"class C1 {\n  C1(this.v);\n  int v;\n\n  @override\n  int get hashCode => 1;\n}",
			"  @override\n  String toString() => 'a';\n",
			"void bucket0(List<Object?> pool) {\n  var v = 0;\n  v += bucket0_part0(pool);\n  v += bucket0_part1(pool);\n  sink(0, v);\n}",
			"int bucket0_part1(List<Object?> pool) {\n  var v = 0;\n  v += site700(pool, 0);\n",
			"import 'bench.dart';\nimport 'sites0000.dart';\nimport 'sites0001.dart';\n"},
		"sites0000.dart": {"int site3(List<Object?> pool, int b) {\n  var s = 0;\n  for (var j = 0; j < 2; j++) {\n    s += pool[(b + j) % 7].hashCode;\n  }\n  return s;\n}",
			"String s_site3(List<Object?> pool, int b) {\n", "s += pool[(b + j) % 7].toString();"},
		"drive.dart": {"  final o5 = C5(source(5));\n  o5.v = 1;\n  pool[5] = o5;\n", "  pool[6] = s_C6(sourceString(6));\n",
			"  sink(7, pool[1].hashCode);\n", "  sinkString(7, pool[1].toString());\n",
			"void drive() {\n  final pool = List<Object?>.filled(7, null);\n  build0(pool);\n  run0(pool);\n  quiet0(pool);\n}"},
	} {
		for _, w := range parts {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%.3000s", name, w, files[name])
			}
		}
	}
	for _, f := range p.Flows {
		source, sink := "source(", "sink("
		if f.Type == "string" {
			source, sink = "sourceString(", "sinkString("
		}
		checkAt(t, files, f.Source, source)
		checkAt(t, files, f.Sink, sink)
	}
	// per lane: 7 methods, 750 places, 7 buckets; two part functions for buckets 0 and 1 (108 places) and for the others (107); build,
	// run, quiet and the driver
	if c := p.Meta.Counts; c.Functions != 2*(764+14+4) || c.Types != 14 || c.Sources != 14 || c.Sinks != 16 {
		t.Errorf("counts %+v", c)
	}
}

// TestDartTostringBuilds builds and runs programs that are not committed and checks their truth: three classes per place with fewer
// and more places than classes, buckets in part functions, and more classes and quiet classes than one part holds.
func TestDartTostringBuilds(t *testing.T) {
	testtool.Need(t, "dart")
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"mixed": 3, "places": 5}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"mixed": 3, "places": 50}},
		{N: 3, Types: "string", Knobs: KnobSet{"mixed": 3, "places": 500}},
		{N: 607, Types: "int", Knobs: KnobSet{"mixed": 1}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, dartTostringProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
