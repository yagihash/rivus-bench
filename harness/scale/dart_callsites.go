package scale

import "fmt"

func init() { RegisterShape("dart", "callsites", dartCallsites) }

// dartCallsites is `callsites` (PLAN §1.5): one helper returns its argument, N units each sink the result of the helper called on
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
		for i := 0; i < o.N; i++ {
			c := (i + 1) % o.N
			fn := fmt.Sprintf("%su%d", l.Prefix, i)
			rows = append(rows,
				Flow{Flow: true, Func: fn, ID: fmt.Sprintf("%s-%d-%d", l.Name, i, i), Sink: pos[l.Name][i].sink, Source: pos[l.Name][i].src, Type: l.Name, SrcID: i, SinkID: i},
				Flow{Func: fn, ID: fmt.Sprintf("%s-%d-%d", l.Name, c, i), Sink: pos[l.Name][i].sink, Source: pos[l.Name][c].src, Type: l.Name, SrcID: c, SinkID: i})
		}
	}
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: n * (o.N + 1), Sources: n * o.N, Sinks: n * o.N}}}, nil
}
