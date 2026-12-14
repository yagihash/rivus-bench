package scale

import "fmt"

func init() { RegisterShape("dart", "callsites", dartCallsites) }

// dartCallsites is `callsites`: one helper returns its argument, N units each sink the result of the helper called on
// their own source. The meaning table: source i reaches sink i only; the control of sink i is source (i+1) mod N.
func dartCallsites(o Options) (Program, error) {
	lanes := dartLanes(o)
	files := dartSplit(o.N, o.PerFile)
	type at struct{ src, sink string }
	pos := map[string][]at{} // lane -> unit -> positions
	var srcs []Source
	for f := 0; f < files; f++ {
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		if f > 0 {
			w.Line(fmt.Sprintf("import '%s';", dartUnitFile(0)))
		}
		if f == 0 {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("%s %sid(%s x) => x;", l.Type, l.Prefix, l.Type))
			}
		}
		file := dartUnitFile(f)
		for i := f * o.PerFile; i < o.N && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("void %su%d() {", l.Prefix, i))
				w.Open()
				k := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %sid(", i, l.Prefix))
				s := w.Tok(l.Source + "(")
				w.Tok(fmt.Sprintf("%d)));", i))
				w.End()
				w.Close()
				w.Line("}")
				pos[l.Name] = append(pos[l.Name], at{s.At(file), k.At(file)})
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	srcs = append(srcs, Source{"bench.dart", []byte(dartBench)}, dartRun(files, lanes, o.N))
	var rows []Flow
	for _, l := range lanes {
		p := pos[l.Name]
		rows = append(rows, unitRows("callsites", o.N, l.Name, l.Prefix, func(id int) string { return p[id].src }, func(id int) string { return p[id].sink })...)
	}
	sh, _ := ShapeByName("callsites")
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: sh.Functions(o.N) * n, Types: sh.Types(o.N) * n, Sources: sh.Sources(o.N) * n, Sinks: sh.Sinks(o.N) * n}}}, nil
}
