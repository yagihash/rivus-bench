package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("dart", "funnel", dartFunnel) }

// dartFunnel renders funnel (see funnel.go). With -place app the library is a file of the program; with -place dep it is the hosted
// package funnellib 1.0.0 (dart_pubcache.go).
func dartFunnel(o Options) (Program, error) {
	lanes := dartLanes(o)
	ver, _, err := readToolchain(o.Root, "dart")
	if err != nil {
		return Program{}, err
	}
	env := "environment:\n  sdk: ^" + ver + "\n"
	dep := o.Place == PlaceDep
	appImport, appPath := funnelLib+".dart", ""
	if dep {
		appImport, appPath = "package:"+funnelLib+"/"+funnelLib+".dart", pubApp+"/"
	}
	var b strings.Builder
	levels := o.knob("levels")
	for _, l := range lanes {
		exec := func(k int) string { return fmt.Sprintf("%sexec%d", l.Prefix, k) }
		fmt.Fprintf(&b, "\n%s %srun(%s Function() fn) => %s(() => fn());\n", l.Type, l.Prefix, l.Type, exec(1))
		for k := 1; k <= levels; k++ {
			body := "f()"
			if k < levels {
				body = fmt.Sprintf("%s(() => f())", exec(k+1))
			}
			fmt.Fprintf(&b, "\n%s %s(%s Function() f) => %s;\n", l.Type, exec(k), l.Type, body)
		}
	}
	lib := Source{funnelLib + ".dart", []byte(strings.TrimPrefix(b.String(), "\n"))}

	at := newLaneSites()
	captures := o.knob("captures")
	var app []Source
	var paths []string
	for f := 0; f < dartSplit(o.N, o.PerFile); f++ {
		file := dartUnitFile(f)
		paths = append(paths, file)
		path := appPath + file
		w := &Writer{Indent: "  "}
		w.Line("import '" + appImport + "';")
		w.Line("import 'bench.dart';")
		for _, l := range lanes {
			if f == 0 {
				w.Line("")
				w.Line(fmt.Sprintf("%s %sseen = %s;", l.Type, l.Prefix, l.Zero))
			}
		}
		if f > 0 {
			w.Line("import 'u0000.dart';") // seen
		}
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			from, to := funnelSite(i, o.N)
			for _, l := range lanes {
				src, sink := at.lane(l)
				w.Line("")
				w.Line(fmt.Sprintf("void %ssite%d() {", l.Prefix, i))
				w.Open()
				if from < 0 {
					w.Line("final c0 = " + l.Lit + ";")
				} else {
					w.Tok("final c0 = ")
					src[from] = w.Tok(l.Source + "(").At(path)
					w.Tok(fmt.Sprintf("%d);", from))
					w.End()
				}
				for j := 1; j < captures; j++ {
					w.Line(fmt.Sprintf("final c%d = %s;", j, l.Lit))
				}
				if to >= 0 {
					sink[to] = w.Tok(l.Sink + "(").At(path)
					w.Tok(fmt.Sprintf("%d, ", to))
				}
				w.Tok(l.Prefix + "run(() {")
				w.End()
				w.Open()
				for j := 1; j < captures; j++ {
					w.Line(fmt.Sprintf("%sseen = c%d;", l.Prefix, j))
				}
				w.Line("return c0;")
				w.Close()
				if to >= 0 {
					w.Line("}));")
				} else {
					w.Line("});")
				}
				w.Close()
				w.Line("}")
			}
		}
		app = append(app, Source{file, w.Bytes()})
	}
	run := dartRunPaths(paths, lanes, 3, func(l Lane) []string {
		var c []string
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("%ssite%d();", l.Prefix, i))
		}
		return c
	})
	app = append(app, Source{"bench.dart", []byte(dartBench)}, run)
	if !dep {
		return funnelProgram(o, at, lanes, append(app, lib), 0), nil
	}
	pkg := []Source{{"pubspec.yaml", []byte("name: " + funnelLib + "\nversion: 1.0.0\n\n" + env)}, {"lib/" + lib.Name, lib.Text}}
	hosted := dartHosted(funnelLib, ver, pkg)
	return funnelProgram(o, at, lanes, hosted.program(env, app), len(pkg)), nil
}
