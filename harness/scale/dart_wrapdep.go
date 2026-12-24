package scale

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func init() { RegisterShape("dart", "wrapdep", dartWrapdep) }

// dartWrapdep renders wrapdep (see wrapdep in shapes.go): the dependency is wraplib 1.0.0, hosted at https://example.invalid, with
// wrap0..wrapN (string lane s_wrap0..) in files of -per-file levels; the application has the entry u0. The generator writes the
// whole cache, and the lock file and the content hash that pub checks against it.
func dartWrapdep(o Options) (Program, error) {
	lanes := dartLanes(o)
	ver, _, err := readToolchain(o.Root, "dart")
	if err != nil {
		return Program{}, err
	}
	env := "environment:\n  sdk: ^" + ver + "\n"
	lib := []Source{{"pubspec.yaml", []byte("name: wraplib\nversion: 1.0.0\n\n" + env)}}
	libFiles := dartSplit(o.N+1, o.PerFile)
	var exports strings.Builder
	for f := 0; f < libFiles; f++ {
		pieces := []string{"import '../wraplib.dart';\n"}
		for k := f * o.PerFile; k < min(o.N+1, (f+1)*o.PerFile); k++ {
			for _, l := range lanes {
				body := "f()"
				if k > 0 {
					body = fmt.Sprintf("%swrap%d(() => f())", l.Prefix, k-1)
				}
				pieces = append(pieces, fmt.Sprintf("%s %swrap%d(%s Function() f) => %s;\n", l.Type, l.Prefix, k, l.Type, body))
			}
		}
		name := fmt.Sprintf("l%04d.dart", f)
		fmt.Fprintf(&exports, "export 'src/%s';\n", name)
		lib = append(lib, Source{"lib/src/" + name, []byte(strings.Join(pieces, "\n"))})
	}
	lib = append(lib, Source{"lib/wraplib.dart", []byte(exports.String())})
	hosted := dartHosted("wraplib", ver, lib)

	file := dartUnitFile(0)
	path := pubApp + "/" + file
	w := &Writer{Indent: "  "}
	w.Line("import 'package:wraplib/wraplib.dart';")
	w.Line("import 'bench.dart';")
	srcAt, sink := map[string]map[int]string{}, map[string]map[int]string{}
	for _, l := range lanes {
		w.Line("")
		w.Line(fmt.Sprintf("void %su0() {", l.Prefix))
		w.Open()
		w.Tok("final held = ")
		s := w.Tok(l.Source + "(")
		w.Tok("0);")
		w.End()
		srcAt[l.Name] = map[int]string{0: s.At(path)}
		sink[l.Name] = map[int]string{}
		for j, v := range []string{"held", l.Lit} {
			p := w.Tok(l.Sink + "(")
			w.Tok(fmt.Sprintf("%d, %swrap%d(() => %s));", j, l.Prefix, o.N, v))
			w.End()
			sink[l.Name][j] = p.At(path)
		}
		w.Close()
		w.Line("}")
	}
	sh, _ := ShapeByName("wrapdep")
	run := dartRunEntries(1, lanes, sh.Sources(o.N), func(l Lane) []string { return []string{l.Prefix + "u0();"} })
	app := []Source{{"bench.dart", []byte(dartBench)}, run, {file, w.Bytes()}}
	srcs := hosted.program(env, app)
	var rows []Flow
	for _, l := range lanes {
		rows = append(rows, dartRows("wrapdep", o.N, l, srcAt[l.Name], sink[l.Name], func(int) string { return l.Prefix + "u0" })...)
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl,
		LibFuncs: (o.N + 1) * nl, LibFiles: len(lib)}
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: c, Dependency: dependencyOf(o)}}, nil
}

// dartResolveCopy copies the program in dir below tmp and runs `dart pub get` in its application, offline, with PUB_CACHE at the
// copy's cache. It returns the copy's application directory and the environment to compile it in.
func dartResolveCopy(dir, tmp string, dep Dependency) (app string, env []string, err error) {
	root := filepath.Join(tmp, "program")
	if err := os.CopyFS(root, os.DirFS(dir)); err != nil {
		return "", nil, err
	}
	app = filepath.Join(root, dep.App)
	env = append(os.Environ(), "PUB_CACHE="+filepath.Join(root, dep.Dir))
	get := exec.Command("dart", "pub", "get", "--offline", "--enforce-lockfile")
	get.Dir, get.Env = app, env
	if out, err := get.CombinedOutput(); err != nil {
		return "", nil, fmt.Errorf("dart pub get: %v\n%s", err, out)
	}
	return app, env, nil
}
