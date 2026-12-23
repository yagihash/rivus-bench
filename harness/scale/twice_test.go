package scale

import (
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// TestTwiceRows: source 0 reaches the sink and source 1 is its control, whatever -n is, above run_max_n too.
func TestTwiceRows(t *testing.T) {
	for _, n := range []int{3, twiceRunMaxN, MaxN} {
		var got []Reach
		var flow []bool
		for _, r := range shape(t, "twice").Rows(n, "int") {
			got = append(got, Reach{Src: r.SrcID, Sink: r.SinkID})
			flow = append(flow, r.Flow)
		}
		if !slices.Equal(got, []Reach{{Src: 0, Sink: 0}, {Src: 1, Sink: 0}}) || !slices.Equal(flow, []bool{true, false}) {
			t.Errorf("n=%d: rows %v flow %v", n, got, flow)
		}
	}
}

// TestTwiceForm: in each language, f0 returns its argument, fk calls f(k-1) twice (across files too), and the entry gives the
// result for source 0 to the sink and drops the one for source 1.
func TestTwiceForm(t *testing.T) {
	for lang, c := range map[string]map[string][]string{
		"go": {
			"u0000.go": {"func f0(s int) int {\n\treturn s\n}", "func s_f1(s string) string {\n\treturn s_f0(s_f0(s))\n}"},
			"u0001.go": {"func f3(s int) int {\n\treturn f2(f2(s))\n}", "func u0() {\n\tsink(0, f3(source(0)))\n\tf3(source(1))\n}",
				"func s_u0() {\n\tsinkString(0, s_f3(sourceString(0)))\n\ts_f3(sourceString(1))\n}"},
		},
		"dart": {
			"u0000.dart": {"int f0(int s) {\n  return s;\n}", "String s_f1(String s) {\n  return s_f0(s_f0(s));\n}"},
			"u0001.dart": {"import 'u0000.dart';", "int f2(int s) {\n  return f1(f1(s));\n}",
				"void u0() {\n  sink(0, f3(source(0)));\n  f3(source(1));\n}"},
		},
		"rust": {
			"u0000.rs": {"pub fn f0(s: i64) -> i64 {\n    s\n}", "pub fn s_f1(s: String) -> String {\n    s_f0(s_f0(s))\n}"},
			"u0001.rs": {"use crate::u0000::f1;", "use crate::u0000::s_f1;", "pub fn u0() {\n    sink(0, f3(source(0)));\n    f3(source(1));\n}",
				"sink_string(0, &s_f3(source_string(0)));"},
		},
	} {
		p, err := GenerateChecked(Options{Lang: lang, Shape: "twice", N: 3, PerFile: 2, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, s := range p.Sources {
			files[s.Name] = string(s.Text)
			if strings.HasSuffix(s.Name, ".go") {
				if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
					t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
				}
			}
		}
		for _, f := range p.Flows {
			checkAt(t, files, f.Source, "source")
			checkAt(t, files, f.Sink, "sink")
		}
		for file, want := range c {
			for _, w := range want {
				if !strings.Contains(files[file], w) {
					t.Errorf("%s: %s does not have %q:\n%s", lang, file, w, files[file])
				}
			}
		}
		if p.Meta.RunMaxN != twiceRunMaxN {
			t.Errorf("%s: run_max_n %d", lang, p.Meta.RunMaxN)
		}
	}
}

// TestTwiceTableIsTaken: at sizes that are run, the rows of the table are what running the program gives (CheckPasses), in each
// language: one function a file and several.
func TestTwiceTableIsTaken(t *testing.T) {
	for _, lang := range []string{"go", "dart", "rust"} {
		t.Run(lang, func(t *testing.T) {
			switch lang {
			case "go":
				needGo(t)
			case "dart":
				testtool.Need(t, "dart")
			case "rust":
				rustEnvOK(t)
			}
			for _, o := range []Options{{N: 4, PerFile: 1}, {N: 9, PerFile: 4}} {
				o.Lang, o.Shape, o.Root = lang, "twice", repoRoot(t)
				p, err := Generate(o)
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				if err := WriteDir(dir, p); err != nil {
					t.Fatal(err)
				}
				if err := CheckDir(dir); err != nil {
					t.Errorf("-n %d: %v", o.N, err)
				}
			}
		})
	}
}

// TestTwiceRunMaxN: the check refuses a program above run_max_n and says why, without running it, and accepts one at run_max_n, in Go
// and in Rust, where the run is the slowest.
func TestTwiceRunMaxN(t *testing.T) {
	for _, lang := range []string{"go", "rust"} {
		t.Run(lang, func(t *testing.T) {
			if lang == "go" {
				needGo(t)
			} else {
				rustEnvOK(t)
			}
			write := func(n int) string {
				p, err := Generate(Options{Lang: lang, Shape: "twice", N: n, Root: repoRoot(t)})
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				if err := WriteDir(dir, p); err != nil {
					t.Fatal(err)
				}
				return dir
			}
			err := CheckDir(write(twiceRunMaxN + 1))
			for _, want := range []string{"-n 25 is above run_max_n 24", "run time", "static analysis only"} {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("error %v, want %q", err, want)
				}
			}
			dir := write(twiceRunMaxN)
			meta, err := os.ReadFile(filepath.Join(dir, "meta.json"))
			if err != nil || !strings.Contains(string(meta), `"run_max_n":24`) {
				t.Errorf("meta.json (%v):\n%s", err, meta)
			}
			if err := CheckDir(dir); err != nil {
				t.Errorf("-n %d: %v", twiceRunMaxN, err)
			}
		})
	}
}
