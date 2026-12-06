package scale

import "fmt"

func init() { RegisterShape("rust", "closure", renderRustClosure) }

// renderRustClosure is the shape `closure` (PLAN §1.8): one helper `apply(f: &dyn Fn(T) -> T, x: T) -> T` (one instance, a trait
// object) and N functions that each capture their own source in a local, build a closure that adds it to its argument and pass the
// closure to the helper. The meaning table is ShapeTables' closure: source i reaches sink i only. The helper is in u0000.rs.
func renderRustClosure(o Options) (Program, error) {
	lanes := rustLanes(o)
	files := rustFiles(o.N, o.PerFile)
	shape, _ := ShapeByName("closure")
	type at struct{ src, sink Pos }
	where := map[string][]at{}
	calls := map[string][]string{}
	sources := map[string]int{}
	var srcs []Source
	for f := 0; f < files; f++ {
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		if f == 0 {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %sapply(f: &dyn Fn(%s) -> %s, x: %s) -> %s { f(x) }", l.Prefix, l.Type, l.Type, l.Type, l.Type))
			}
		}
		for i := f * o.PerFile; i < o.N && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				lit := l.Lit
				if l.Name == "string" {
					lit += ".to_string()"
				}
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su%d() {", l.Prefix, i))
				w.Open()
				w.Tok("let k = ")
				src := w.Tok(l.Source + "(")
				w.Tok(fmt.Sprintf("%d);", i))
				w.End()
				sink := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %scrate::%s::%sapply(&move |x| %s, %s));", i, ampOf(l), rustMod(0), l.Prefix, l.Step("x", "k"), lit))
				w.End()
				w.Close()
				w.Line("}")
				where[l.Name] = append(where[l.Name], at{src, sink})
				calls[l.Name] = append(calls[l.Name], fmt.Sprintf("crate::%s::%su%d()", rustMod(f), l.Prefix, i))
			}
		}
		srcs = append(srcs, Source{rustFile(f), w.Bytes()})
	}
	var flows []Flow
	for _, l := range lanes {
		sources[l.Name] = o.N
		for _, r := range shape.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID)
			r.Sink = where[l.Name][r.SinkID].sink.At(rustFile(rustUnitFile(r.SinkID, o.PerFile)))
			r.Source = where[l.Name][r.SrcID].src.At(rustFile(rustUnitFile(r.SrcID, o.PerFile)))
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustSupport(files)...)
	srcs = append(srcs, rustRun(calls, sources))
	n := len(lanes)
	return Program{Sources: srcs, Flows: flows,
		Meta: Meta{Counts: Counts{Functions: (o.N + 1) * n, Sources: o.N * n, Sinks: o.N * n}}}, nil
}
