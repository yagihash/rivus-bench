package scale

import "fmt"

func init() { RegisterShape("rust", "twice", renderRustTwice) }

// renderRustTwice is the shape `twice` (see twice in shapes.go): the functions f0..fn (string lane s_f0.., which moves a String
// through them) and the entry u0, which is in the file of fn. A file uses the functions of the file before it that its first one
// calls.
func renderRustTwice(o Options) (Program, error) {
	lanes := rustLanes(o)
	files := rustFiles(o.N+1, o.PerFile)
	shape, _ := ShapeByName("twice")
	src, sink := map[string]map[int]string{}, map[string]map[int]string{}
	calls := map[string][]string{}
	sources := map[string]int{}
	var srcs []Source
	for fi := 0; fi < files; fi++ {
		w := &Writer{Indent: "    "}
		file := rustFile(fi)
		lo := fi * o.PerFile
		hasEntry := o.N < lo+o.PerFile
		if hasEntry {
			w.Line(rustUses(lanes))
		}
		if fi > 0 {
			for _, l := range lanes {
				w.Line(fmt.Sprintf("use crate::%s::%sf%d;", rustMod(fi-1), l.Prefix, lo-1))
			}
		}
		for i := lo; i <= o.N && i < lo+o.PerFile; i++ {
			for _, l := range lanes {
				if w.Lines() > 0 { // no blank line at the top of a file
					w.Line("")
				}
				w.Line(fmt.Sprintf("pub fn %sf%d(s: %s) -> %s {", l.Prefix, i, l.Type, l.Type))
				w.Open()
				if i == 0 {
					w.Line("s")
				} else {
					w.Line(fmt.Sprintf("%sf%d(%sf%d(s))", l.Prefix, i-1, l.Prefix, i-1))
				}
				w.Close()
				w.Line("}")
				if i < o.N {
					continue
				}
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su0() {", l.Prefix))
				w.Open()
				pos := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("0, %s%sf%d(", ampOf(l), l.Prefix, o.N))
				first := w.Tok(l.Source + "(")
				w.Tok("0)));")
				w.End()
				w.Tok(fmt.Sprintf("%sf%d(", l.Prefix, o.N))
				second := w.Tok(l.Source + "(")
				w.Tok("1));")
				w.End()
				w.Close()
				w.Line("}")
				sink[l.Name] = map[int]string{0: pos.At(file)}
				src[l.Name] = map[int]string{0: first.At(file), 1: second.At(file)}
				calls[l.Name] = []string{fmt.Sprintf("crate::%s::%su0()", rustMod(fi), l.Prefix)}
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	var flows []Flow
	for _, l := range lanes {
		sources[l.Name] = shape.Sources(o.N)
		for _, r := range shape.Rows(o.N, l.Name) {
			r.Func, r.Source, r.Sink = l.Prefix+"u0", src[l.Name][r.SrcID], sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustSupport(files)...)
	srcs = append(srcs, rustRun(calls, sources))
	n := len(lanes)
	c := Counts{Functions: shape.Functions(o.N) * n, Sources: shape.Sources(o.N) * n, Sinks: shape.Sinks(o.N) * n}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}
