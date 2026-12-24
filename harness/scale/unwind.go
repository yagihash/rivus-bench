package scale

import "fmt"

// What the renderers of unwind (see unwind in shapes.go) share. The library is the types Node, Builder and Failure (string lane
// SNode, SBuilder, SFailure), the builder's constructor, element and cur, and one function per level, -per-file levels a file; it
// holds no source and no sink. The application has the entry u0, which makes the builder, calls the outermost level and catches.

// unwindLib is the name of the library.
const unwindLib = "unwindlib"

// unwindName is the name of element k of level i: a constant that no sink reads.
func unwindName(o Options, i, k int) int { return i*o.knob("siblings") + k }

// unwindThrows says whether the deepest element of the program throws (-throw).
func (o Options) unwindThrows() bool { return o.Throw != ThrowNo }

// unwindProgram is the rows and the counts of an unwind program. libFiles is how many files the dependency has; it is written only
// for -place dep.
func (a laneSites) unwindProgram(o Options, lanes []Lane, sources []Source, libFiles int) Program {
	sh, _ := ShapeByName("unwind")
	sh = sh.WithThrow(o.unwindThrows())
	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su0", l.Prefix)
			r.Source, r.Sink = a.src[l.Name][r.SrcID], a.sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	if o.Place == PlaceDep {
		c.LibFuncs, c.LibFiles = (sh.Functions(o.N)-1)*nl, libFiles // all but the entry
	}
	return Program{Sources: sources, Flows: flows, Meta: Meta{Counts: c, Dependency: dependencyOf(o)}}
}
