package scale

import "fmt"

func init() { RegisterShape("dart", "twice", dartTwice) }

// dartTwice is `twice` (see twice in shapes.go): the functions f0..fn (string lane s_f0..) and the entry u0, which is in the
// file of fn. A file imports the file before it, which holds the function that its first one calls.
func dartTwice(o Options) (Program, error) {
	lanes := dartLanes(o)
	files := dartSplit(o.N+1, o.PerFile)
	src, sink := map[string]map[int]string{}, map[string]map[int]string{}
	var srcs []Source
	for fi := 0; fi < files; fi++ {
		w := &Writer{Indent: "  "}
		file := dartUnitFile(fi)
		lo := fi * o.PerFile
		if o.N < lo+o.PerFile { // the entry is here
			w.Line("import 'bench.dart';")
		}
		if fi > 0 {
			w.Line(dartImportLine(file, dartUnitFile(fi-1)))
		}
		for i := lo; i <= o.N && i < lo+o.PerFile; i++ {
			for _, l := range lanes {
				if w.Lines() > 0 { // no blank line at the top of a file
					w.Line("")
				}
				w.Line(fmt.Sprintf("%s %sf%d(%s s) {", l.Type, l.Prefix, i, l.Type))
				w.Open()
				if i == 0 {
					w.Line("return s;")
				} else {
					w.Line(fmt.Sprintf("return %sf%d(%sf%d(s));", l.Prefix, i-1, l.Prefix, i-1))
				}
				w.Close()
				w.Line("}")
				if i < o.N {
					continue
				}
				w.Line("")
				w.Line(fmt.Sprintf("void %su0() {", l.Prefix))
				w.Open()
				pos := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("0, %sf%d(", l.Prefix, o.N))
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
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	sh, _ := ShapeByName("twice")
	run := dartRunEntries(files, lanes, sh.Sources(o.N), func(l Lane) []string { return []string{l.Prefix + "u0();"} })
	srcs = append(srcs, Source{"bench.dart", []byte(dartBench)}, run)
	var rows []Flow
	for _, l := range lanes {
		rows = append(rows, dartRows("twice", o.N, l, src[l.Name], sink[l.Name], func(int) string { return l.Prefix + "u0" })...)
	}
	n := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * n, Sources: sh.Sources(o.N) * n, Sinks: sh.Sinks(o.N) * n}
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: c}}, nil
}
