package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("go", "wrapdep", goWrapdep) }

// goWrapdep renders wrapdep (see wrapdep in shapes.go): the dependency is the module wraplib (wraplib/, one package, a `replace` of
// the root module) with Wrap0..WrapN (string lane SWrap0..) in files of -per-file levels; the application is package main with the
// entry u0.
func goWrapdep(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	mod, lib := goReplaced(mod, "wraplib")
	srcs := []Source{{"bench.go", []byte(goBench)}, mod, lib}
	name := func(l Lane, k int) string {
		if l.Name == "string" {
			return fmt.Sprintf("SWrap%d", k)
		}
		return fmt.Sprintf("Wrap%d", k)
	}
	libFiles := goFiles(o.N+1, o.PerFile)
	for f := 0; f < libFiles; f++ {
		var b strings.Builder
		b.WriteString("package wraplib\n")
		for k := f * o.PerFile; k <= o.N && goFileOf(k, o.PerFile) == f; k++ {
			for _, l := range lanes {
				body := "f()"
				if k > 0 {
					body = fmt.Sprintf("%s(func() %s { return f() })", name(l, k-1), l.Type)
				}
				fmt.Fprintf(&b, "\nfunc %s(f func() %s) %s {\n\treturn %s\n}\n", name(l, k), l.Type, l.Type, body)
			}
		}
		srcs = append(srcs, Source{fmt.Sprintf("wraplib/l%04d.go", f), []byte(b.String())})
	}
	file := goUnitFile(0)
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	w.Line("")
	w.Line(`import "wraplib"`)
	src, sink := map[string]string{}, map[string][2]string{}
	for _, l := range lanes {
		w.Line("")
		w.Line(fmt.Sprintf("func %su0() {", l.Prefix))
		w.Open()
		w.Tok("held := ")
		s := w.Tok(l.Source + "(")
		w.Tok("0)")
		w.End()
		var at [2]string
		for j, v := range []string{"held", l.Lit} {
			p := w.Tok(l.Sink + "(")
			w.Tok(fmt.Sprintf("%d, wraplib.%s(func() %s { return %s }))", j, name(l, o.N), l.Type, v))
			w.End()
			at[j] = p.At(file)
		}
		w.Close()
		w.Line("}")
		src[l.Name], sink[l.Name] = s.At(file), at
	}
	srcs = append(srcs, Source{file, w.Bytes()})
	sh, _ := ShapeByName("wrapdep")
	srcs = append(srcs, goRun(lanes, sh.Sources(o.N), nil, func(l Lane) []string { return []string{l.Prefix + "u0()"} }))
	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func, r.Source, r.Sink = l.Prefix+"u0", src[l.Name], sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl,
		LibFuncs: (o.N + 1) * nl, LibFiles: libFiles + 1} // the sources and go.mod
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c, Dependency: &Dependency{Dir: "wraplib", Kind: "module"}}}, nil
}
