package scale

import "fmt"

func init() { RegisterShape("dart", "closure", dartClosure) }

// dartClosure is `closure` (PLAN §1.8): one helper apply(f, x) calls f(x); unit i captures its own source in k, passes a closure
// that adds k to its argument and sinks the result. The meaning table is ShapeTables["closure"]: source i reaches sink i only.
func dartClosure(o Options) (Program, error) {
	lanes := dartLanes(o)
	files := dartSplit(o.N, o.PerFile)
	src, sink := map[string]map[int]string{}, map[string]map[int]string{}
	var srcs []Source
	for f := 0; f < files; f++ {
		w := &Writer{Indent: "  "}
		file := dartUnitFile(f)
		w.Line("import 'bench.dart';")
		if f > 0 {
			w.Line(fmt.Sprintf("import '%s';", dartUnitFile(0)))
		}
		if f == 0 {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("%s %sapply(%s Function(%s) f, %s x) => f(x);", l.Type, l.Prefix, l.Type, l.Type, l.Type))
			}
		}
		for i := f * o.PerFile; i < o.N && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				if src[l.Name] == nil {
					src[l.Name], sink[l.Name] = map[int]string{}, map[int]string{}
				}
				w.Line("")
				w.Line(fmt.Sprintf("void %su%d() {", l.Prefix, i))
				w.Open()
				w.Tok("final k = ")
				src[l.Name][i] = w.Tok(fmt.Sprintf("%s(%d)", l.Source, i)).At(file)
				w.Tok(";")
				w.End()
				sink[l.Name][i] = w.Tok(l.Sink + "(").At(file)
				w.Tok(fmt.Sprintf("%d, %sapply((%s x) => x + k, %s));", i, l.Prefix, l.Type, l.Lit))
				w.End()
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	srcs = append(srcs, Source{"bench.dart", []byte(dartBench)}, dartRun(files, lanes, o.N))
	var rows []Flow
	for _, l := range lanes {
		rows = append(rows, dartRows("closure", o.N, l, src[l.Name], sink[l.Name], func(j int) string { return fmt.Sprintf("%su%d", l.Prefix, j) })...)
	}
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: n * (o.N + 1), Sources: n * o.N, Sinks: n * o.N}}}, nil
}
