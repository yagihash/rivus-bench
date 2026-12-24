package scale

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The Lane values of Dart. Step takes the constant as decimal digits.
var (
	DartInt = Lane{Name: "int", Type: "int", Source: "source", Sink: "sink", Lit: "1", Zero: "0",
		Step: func(x, c string) string { return x + " + " + c },
		Cond: func(x string) string { return x + " >= 0" }}
	DartString = Lane{Name: "string", Type: "String", Source: "sourceString", Sink: "sinkString", Lit: "'a'", Zero: "''", Prefix: "s_",
		Step: func(x, c string) string { return x + " + '" + c + "'" },
		Cond: func(x string) string { return x + ".length > 5" }}
)

func init() { RegisterLang("dart", checkDart) }

// dartLanes are the lanes of the options, as Lane values.
func dartLanes(o Options) []Lane {
	var ls []Lane
	for _, n := range o.Lanes() {
		if n == "int" {
			ls = append(ls, DartInt)
		} else {
			ls = append(ls, DartString)
		}
	}
	return ls
}

func dartUnitFile(f int) string { return fmt.Sprintf("u%04d.dart", f) }

// dartSplit is the file splitter: unit i lives in file i/perFile. It returns the number of files.
func dartSplit(n, perFile int) int { return (n + perFile - 1) / perFile }

// dartBench is the support file, the same text for every shape: the selection state, the sources and sinks, and main.
const dartBench = `import 'dart:convert';
import 'dart:io';

import 'run.dart';

int _lane = -1;
int _sel = -1;
int _val = 0;
final Map<int, Object?> _sinks = {};

int source(int k) => (_lane == 0 && _sel == k) ? _val : 100 + k;

String sourceString(int k) => (_lane == 1 && _sel == k) ? 'src$_val' : 'c$k';

void sink(int j, int v) {
  _sinks[j] = v;
}

void sinkString(int j, String v) {
  _sinks[j] = v;
}

void main(List<String> args) {
  if (args.isEmpty) {
    run_int();
    run_string();
    return;
  }
  if (args.length != 2 || args[0] != '-flows') {
    stderr.writeln('usage: bench [-flows v1,v2,...]');
    exit(2);
  }
  final vals = args[1].split(',').map(int.parse).toList();
  final passes = <Object?>[];
  for (var lane = 0; lane < 2; lane++) {
    final count = lane == 0 ? intSources : stringSources;
    for (var k = 0; k < count; k++) {
      for (final v in vals) {
        _sinks.clear();
        _lane = lane;
        _sel = k;
        _val = v;
        if (lane == 0) {
          run_int();
        } else {
          run_string();
        }
        final ids = _sinks.keys.toList()..sort();
        passes.add({
          'lane': lane == 0 ? 'int' : 'string',
          'src': k,
          'val': v,
          'sinks': {for (final j in ids) '$j': _sinks[j]},
        });
      }
    }
  }
  print(jsonEncode(passes));
}
`

// dartRun is run.dart: the entry units of each lane and how many sources each lane has.
func dartRun(files int, lanes []Lane, n int) Source {
	return dartRunEntries(files, lanes, n, func(l Lane) []string {
		var c []string
		for i := 0; i < n; i++ {
			c = append(c, fmt.Sprintf("%su%d();", l.Prefix, i))
		}
		return c
	})
}

// dartRunEntries is run.dart with the lines of each lane's entry function chosen by the shape; n is the number of source ids.
func dartRunEntries(files int, lanes []Lane, n int, entry func(Lane) []string) Source {
	var ps []string
	for f := 0; f < files; f++ {
		ps = append(ps, dartUnitFile(f))
	}
	return dartRunPaths(ps, lanes, n, entry)
}

// dartRunPaths is dartRunEntries over the named unit files (the files of a split program live in directories).
func dartRunPaths(paths []string, lanes []Lane, n int, entry func(Lane) []string) Source {
	w := &Writer{Indent: "  "}
	for _, p := range paths {
		w.Line(fmt.Sprintf("import '%s';", p))
	}
	w.Line("")
	has := map[string]bool{}
	for _, l := range lanes {
		has[l.Name] = true
	}
	for _, name := range []string{"int", "string"} {
		c := 0
		if has[name] {
			c = n
		}
		w.Line(fmt.Sprintf("const %sSources = %d;", name, c))
	}
	for _, l := range []Lane{DartInt, DartString} {
		w.Line("")
		w.Line(fmt.Sprintf("void run_%s() {", l.Name))
		w.Open()
		if has[l.Name] {
			for _, c := range entry(l) {
				w.Line(c)
			}
		}
		w.Close()
		w.Line("}")
	}
	return Source{"run.dart", w.Bytes()}
}

// checkDart builds the program with dart compile kernel and runs it. A toolchain other than meta.json's is warned about
// by the command (harness/toolver), not stopped here.
func checkDart(dir string, m Meta) error {
	if _, err := exec.LookPath("dart"); err != nil {
		return fmt.Errorf("dart is not on PATH")
	}
	tmp, err := os.MkdirTemp("", "scale-dart-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	dill := filepath.Join(tmp, "x.dill")
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	var env []string
	dep := dependencyOf(m.dependencyOptions())
	if dep != nil && dep.Kind == "pub-cache" { // pub get writes into the application and into the cache: it runs on a copy
		if abs, env, err = dartResolveCopy(abs, tmp, *dep); err != nil {
			return err
		}
	}
	args := []string{"compile", "kernel", "-o", dill}
	if dep != nil && dep.Kind == "path" { // pub get would write .dart_tool into the committed directory: the package config goes to the temp directory
		pc, err := dartPackageConfig(abs, tmp, dep.Dir, m.LangVersion)
		if err != nil {
			return err
		}
		args = append(args, "--packages="+pc)
	}
	cmd := exec.Command("dart", append(args, "bench.dart")...)
	cmd.Dir, cmd.Env = abs, env
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("dart compile kernel: %v\n%s", err, out)
	}
	if out, err := exec.Command("dart", "run", "--enable-asserts", dill).CombinedOutput(); err != nil {
		return fmt.Errorf("run without arguments: %v\n%s", err, out)
	}
	vals := make([]string, len(m.FlowSources))
	for i, v := range m.FlowSources {
		vals[i] = fmt.Sprint(v)
	}
	out, err := runFlows(exec.Command("dart", "run", "--enable-asserts", dill, "-flows", strings.Join(vals, ",")))
	if err != nil {
		return fmt.Errorf("run -flows: %v", err)
	}
	ps, err := DecodePasses(out)
	if err != nil {
		return err
	}
	return CheckPasses(dir, ps)
}

// dartPackageConfig writes the package_config.json of a bigdep program into tmp, the file `dart pub get` would make: the application
// (scalebench, at dir) and the path package lib (dir/lib). It returns the path of the file.
func dartPackageConfig(dir, tmp, lib, version string) (string, error) {
	uri := func(p string) string { return (&url.URL{Scheme: "file", Path: filepath.ToSlash(p)}).String() }
	lv := strings.Join(strings.SplitN(version, ".", 3)[:2], ".")
	doc := map[string]any{"configVersion": 2, "packages": []map[string]string{
		{"name": lib, "rootUri": uri(filepath.Join(dir, lib)), "packageUri": "lib/", "languageVersion": lv},
		{"name": "scalebench", "rootUri": uri(dir), "packageUri": "lib/", "languageVersion": lv},
	}}
	b, err := json.Marshal(doc)
	if err != nil {
		return "", err
	}
	pc := filepath.Join(tmp, "package_config.json")
	return pc, os.WriteFile(pc, b, 0o644)
}

// dartRows makes the rows of one lane from the shape's table and the positions the renderer wrote: src and sink by id, and fn, the
// function that holds sink j.
func dartRows(shape string, n int, l Lane, src, sink map[int]string, fn func(j int) string) []Flow {
	sh, _ := ShapeByName(shape)
	rows := sh.Rows(n, l.Name)
	for i := range rows {
		rows[i].Source, rows[i].Sink, rows[i].Func = src[rows[i].SrcID], sink[rows[i].SinkID], fn(rows[i].SinkID)
	}
	return rows
}
