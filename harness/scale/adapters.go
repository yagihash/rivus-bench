package scale

import "fmt"

// What the renderers of adapters (see adapters in shapes.go) share. The library is the interface Driver, Real and Wrap0..WrapN-2
// (string lane SDriver, SReal, SWrap0..) in files of -per-file classes, class 0 being Real; it holds no source and no sink. The
// application has logged (the one sink of the log functions), build and the entry u0.

// adapterLib is the name of the library.
const adapterLib = "adapterlib"

// adapterType is the name in a lane of the type base: Real, SReal.
func adapterType(l Lane, base string) string {
	if l.Name == "string" {
		return "S" + base
	}
	return base
}

// adapterClass is the name in a lane of class c: Real, then the wrappers.
func adapterClass(l Lane, c int) string {
	if c == 0 {
		return adapterType(l, "Real")
	}
	return adapterType(l, fmt.Sprintf("Wrap%d", c-1))
}

// adapterSites are the positions of the sources and sinks of a program, by lane and id.
type adapterSites struct{ src, sink map[string]map[int]string }

func newAdapterSites() adapterSites {
	return adapterSites{map[string]map[int]string{}, map[string]map[int]string{}}
}

func (a adapterSites) lane(l Lane) (src, sink map[int]string) {
	if a.src[l.Name] == nil {
		a.src[l.Name], a.sink[l.Name] = map[int]string{}, map[int]string{}
	}
	return a.src[l.Name], a.sink[l.Name]
}

// program is the rows and the counts of an adapters program. libFiles is how many files the dependency has; it is written only for
// -place dep.
func (a adapterSites) program(o Options, lanes []Lane, sources []Source, libFiles int) Program {
	sh, _ := ShapeByName("adapters")
	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = l.Prefix + "u0"
			if r.SinkID == 1 {
				r.Func = l.Prefix + "logged"
			}
			r.Source, r.Sink = a.src[l.Name][r.SrcID], a.sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	if o.Place == PlaceDep {
		c.LibFuncs, c.LibFiles = o.N*nl, libFiles
	}
	return Program{Sources: sources, Flows: flows, Meta: Meta{Counts: c, Dependency: dependencyOf(o)}}
}
