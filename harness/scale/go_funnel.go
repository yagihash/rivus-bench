package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("go", "funnel", goFunnel) }

// goFunnel renders funnel (see funnel.go). With -place app the library is a file of package main; with -place dep it is the module
// example.invalid/funnellib v1.0.0 in a module cache of the program's own (go_modcache.go).
func goFunnel(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	dep := o.Place == PlaceDep
	pkg, q := "main", ""
	if dep {
		pkg, q = funnelLib, funnelLib+"."
	}
	var b strings.Builder
	b.WriteString("package " + pkg + "\n")
	levels := o.knob("levels")
	for _, l := range lanes {
		exec := func(k int) string { return fmt.Sprintf("%sexec%d", l.Prefix, k) }
		fmt.Fprintf(&b, "\nfunc %s(fn func() %s) %s {\n\treturn %s(func() %s { return fn() })\n}\n", laneType(l, "Run"), l.Type, l.Type, exec(1), l.Type)
		for k := 1; k <= levels; k++ {
			body := "f()"
			if k < levels {
				body = fmt.Sprintf("%s(func() %s { return f() })", exec(k+1), l.Type)
			}
			fmt.Fprintf(&b, "\nfunc %s(f func() %s) %s {\n\treturn %s\n}\n", exec(k), l.Type, l.Type, body)
		}
	}
	lib := []Source{{"l0000.go", []byte(b.String())}}

	at := newLaneSites()
	captures := o.knob("captures")
	var app []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		file := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		if dep {
			w.Line("")
			w.Line(`import "example.invalid/` + funnelLib + `"`)
		}
		for _, l := range lanes {
			if f == 0 {
				w.Line("")
				w.Line(fmt.Sprintf("var %sseen %s", l.Prefix, l.Type))
			}
		}
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			from, to := funnelSite(i, o.N)
			for _, l := range lanes {
				src, sink := at.lane(l)
				w.Line("")
				w.Line(fmt.Sprintf("func %ssite%d() {", l.Prefix, i))
				w.Open()
				if from < 0 {
					w.Line("c0 := " + l.Lit)
				} else {
					w.Tok("c0 := ")
					src[from] = w.Tok(l.Source + "(").At(file)
					w.Tok(fmt.Sprintf("%d)", from))
					w.End()
				}
				for j := 1; j < captures; j++ {
					w.Line(fmt.Sprintf("c%d := %s", j, l.Lit))
				}
				if to >= 0 {
					sink[to] = w.Tok(l.Sink + "(").At(file)
					w.Tok(fmt.Sprintf("%d, ", to))
				}
				w.Tok(fmt.Sprintf("%s%s(func() %s {", q, laneType(l, "Run"), l.Type))
				w.End()
				w.Open()
				for j := 1; j < captures; j++ {
					w.Line(fmt.Sprintf("%sseen = c%d", l.Prefix, j))
				}
				w.Line("return c0")
				w.Close()
				if to >= 0 {
					w.Line("}))")
				} else {
					w.Line("})")
				}
				w.Close()
				w.Line("}")
			}
		}
		app = append(app, Source{file, w.Bytes()})
	}
	app = append(app, goRun(lanes, 3, nil, func(l Lane) []string {
		var c []string
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("%ssite%d()", l.Prefix, i))
		}
		return c
	}))

	srcs := []Source{{"bench.go", []byte(goBench)}}
	libFiles := 0
	if dep {
		root, cache, err := goCached(mod, "example.invalid/"+funnelLib, lib)
		if err != nil {
			return Program{}, err
		}
		mod, lib, libFiles = root, cache, len(lib)+1 // the sources and go.mod
	}
	srcs = append(append(append(srcs, mod), lib...), app...)
	return funnelProgram(o, at, lanes, srcs, libFiles), nil
}
