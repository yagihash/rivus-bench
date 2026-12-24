package scale

import "fmt"

// What the renderers of funnel (see funnel in shapes.go) share. The library is run (string lane s_run) and exec1..execL, L = -levels:
// run wraps the closure it gets and hands it to exec1, each exec below L wraps it once more, and execL calls it. The application is
// one function per call site, site0..site(N-1), each with a closure of its own that captures -captures variables: it returns c0 and
// writes the others to seen, which nothing reads. It holds every source and sink.

// funnelLib is the name of the library.
const funnelLib = "funnellib"

// funnelSite is what call site i of n does with the values: the source of its c0, or -1 for a constant, and the sink of the result,
// or -1 for none.
func funnelSite(i, n int) (src, sink int) {
	switch i {
	case 0:
		return 0, 0
	case 1:
		return 2, -1
	case n - 1:
		return 1, 1
	}
	return -1, -1
}

// funnelProgram is the rows and the counts of a funnel program. libFiles is how many files the dependency has; it is written only for
// -place dep.
func funnelProgram(o Options, at laneSites, lanes []Lane, sources []Source, libFiles int) Program {
	sh, _ := ShapeByName("funnel")
	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			site := 0
			if r.SinkID == 1 {
				site = o.N - 1
			}
			r.Func = fmt.Sprintf("%ssite%d", l.Prefix, site)
			r.Source, r.Sink = at.src[l.Name][r.SrcID], at.sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	if o.Place == PlaceDep {
		c.LibFuncs, c.LibFiles = (o.knob("levels")+1)*nl, libFiles
	}
	return Program{Sources: sources, Flows: flows, Meta: Meta{Counts: c, Dependency: dependencyOf(o)}}
}
