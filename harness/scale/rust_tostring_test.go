package scale

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func rustTostringProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "tostring", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustTostringProgram: the classes, a place, a bucket, a bucket in part functions, the uses of the sites files and the
// driver; every row points at its tokens.
func TestRustTostringProgram(t *testing.T) {
	p := rustTostringProgram(t, Options{N: 7, PerFile: 7, Knobs: KnobSet{"places": 750}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, parts := range map[string][]string{
		"u0000.rs": {"pub struct C0 {\n    pub v: i64,\n}\n\nimpl Numer for C0 {\n    fn num(&self) -> i64 {\n        self.v\n    }\n}",
			"impl Numer for C1 {\n    fn num(&self) -> i64 {\n        1\n    }\n}",
			"impl fmt::Display for S_C1 {\n    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {\n        f.write_str(\"a\")\n    }\n}",
			"pub fn bucket0(pool: &[&dyn Numer]) {\n    let mut v = 0;\n    v += bucket0_part0(pool);\n    v += bucket0_part1(pool);\n    sink(0, v);\n}",
			"pub fn s_bucket0(pool: &[&dyn fmt::Display]) {\n    let mut v = String::new();\n    v += &s_bucket0_part0(pool);\n",
			"pub fn bucket0_part1(pool: &[&dyn Numer]) -> i64 {\n    let mut v = 0;\n    v += site700(pool, 0);\n",
			"use crate::sites0000::*;\nuse crate::sites0001::*;\n"},
		"sites0000.rs": {"pub fn site3(pool: &[&dyn Numer], b: usize) -> i64 {\n    let mut s = 0;\n    for j in 0..2 {\n        s += pool[(b + j) % 7].num();\n    }\n    s\n}",
			"s += &pool[(b + j) % 7].to_string();"},
		"drive.rs": {"pub trait Numer {\n    fn num(&self) -> i64;\n}",
			"    let mut o5 = C5 { v: source(5) };\n    o5.v = 1;\n    objs.push(Box::new(o5));\n",
			"    objs.push(Box::new(S_C6 { v: source_string(6) }));\n",
			"    sink(7, pool[1].num());\n", "    sink_string(7, &pool[1].to_string());\n",
			"pub fn drive() {\n    let mut objs: Vec<Box<dyn Numer>> = Vec::with_capacity(7);\n    build0(&mut objs);\n    let pool: Vec<&dyn Numer> = objs.iter().map(|o| o.as_ref()).collect();\n    run0(&pool);\n    quiet0(&pool);\n}"},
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
			source, sink = "source_string(", "sink_string("
		}
		checkAt(t, files, f.Source, source)
		checkAt(t, files, f.Sink, sink)
	}
	// per lane: 7 methods, 750 places, 7 buckets; two part functions for buckets 0 and 1 (108 places) and for the others (107); build,
	// run, quiet and the driver
	if c := p.Meta.Counts; c.Functions != 2*(764+14+4) || c.Types != 15 || c.Sources != 14 || c.Sinks != 16 {
		t.Errorf("counts %+v", c)
	}
}

// TestRustTostringBuilds builds and runs programs that are not committed and checks their truth: three classes per place with fewer
// and more places than classes, buckets in part functions, and more classes and quiet classes than one part holds.
func TestRustTostringBuilds(t *testing.T) {
	testtool.Need(t, "rustc")
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"mixed": 3, "places": 5}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"mixed": 3, "places": 50}},
		{N: 3, Types: "string", Knobs: KnobSet{"mixed": 3, "places": 500}},
		{N: 607, Types: "int", Knobs: KnobSet{"mixed": 1}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, rustTostringProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
