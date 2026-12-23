package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("rust", "wrapdep", rustWrapdep) }

// rustWrapdep renders wrapdep (see wrapdep in shapes.go): the dependency is the path crate wraplib (wraplib/, lib.rs declares the
// files of -per-file levels) with wrap0..wrapN (string lane s_wrap0..); the application is the root crate with the entry u0. The
// callback is a Box<dyn Fn() -> T> handed on by value: a generic parameter would make a new type at every level.
func rustWrapdep(o Options) (Program, error) {
	lanes := rustLanes(o)
	libFiles := rustFiles(o.N+1, o.PerFile)
	srcs := []Source{{"wraplib/Cargo.toml", []byte(rustLibCargo("wraplib"))}}
	var lib strings.Builder
	lib.WriteString("#![allow(unused)]\n\n")
	for f := 0; f < libFiles; f++ {
		pieces := []string{"use crate::*;\n"}
		for k := f * o.PerFile; k < min(o.N+1, (f+1)*o.PerFile); k++ {
			for _, l := range lanes {
				body := "f()"
				if k > 0 {
					body = fmt.Sprintf("%swrap%d(Box::new(move || f()))", l.Prefix, k-1)
				}
				pieces = append(pieces, fmt.Sprintf("pub fn %swrap%d(f: Box<dyn Fn() -> %s>) -> %s {\n    %s\n}\n", l.Prefix, k, l.Type, l.Type, body))
			}
		}
		fmt.Fprintf(&lib, "pub mod %[1]s;\npub use %[1]s::*;\n", fmt.Sprintf("l%04d", f))
		srcs = append(srcs, Source{fmt.Sprintf("wraplib/src/l%04d.rs", f), []byte(strings.Join(pieces, "\n"))})
	}
	srcs = append(srcs, Source{"wraplib/src/lib.rs", []byte(lib.String())})
	file := rustFile(0)
	w := &Writer{Indent: "    "}
	w.Line(rustUses(lanes))
	src, sink := map[string]string{}, map[string][2]string{}
	calls := map[string][]string{}
	sources := map[string]int{}
	sh, _ := ShapeByName("wrapdep")
	for _, l := range lanes {
		w.Line("")
		w.Line(fmt.Sprintf("pub fn %su0() {", l.Prefix))
		w.Open()
		w.Tok("let held = ")
		s := w.Tok(l.Source + "(")
		w.Tok("0);")
		w.End()
		held, konst := "held", l.Lit
		if l.Name == "string" {
			held, konst = "held.clone()", l.Lit+".to_string()"
		}
		var at [2]string
		for j, closure := range []string{"move || " + held, "|| " + konst} {
			p := w.Tok(l.Sink + "(")
			w.Tok(fmt.Sprintf("%d, %swraplib::%swrap%d(Box::new(%s)));", j, ampOf(l), l.Prefix, o.N, closure))
			w.End()
			at[j] = p.At(file)
		}
		w.Close()
		w.Line("}")
		src[l.Name], sink[l.Name] = s.At(file), at
		calls[l.Name] = []string{fmt.Sprintf("crate::%s::%su0()", rustMod(0), l.Prefix)}
		sources[l.Name] = sh.Sources(o.N)
	}
	srcs = append(srcs, Source{file, w.Bytes()})
	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func, r.Source, r.Sink = l.Prefix+"u0", src[l.Name], sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustPathDep(rustSupport(1), "wraplib")...)
	srcs = append(srcs, rustRun(calls, sources))
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl,
		LibFuncs: (o.N + 1) * nl, LibFiles: libFiles + 2} // the sources, lib.rs and Cargo.toml
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c, Dependency: &Dependency{Dir: "wraplib", Kind: "crate"}}}, nil
}
