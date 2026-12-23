package scale

import "fmt"

func init() { RegisterShape("go", "twice", goTwice) }

// goTwice renders twice (see twice in shapes.go): the functions f0..fn (string lane s_f0..) and the entry u0, which is in the
// file of fn. All files are package main, so a call between files needs no import.
func goTwice(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	src, sink := map[string]map[int]string{}, map[string]map[int]string{}
	var srcs []Source
	for file := 0; file < goFiles(o.N+1, o.PerFile); file++ {
		name := goUnitFile(file)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := file * o.PerFile; i <= o.N && goFileOf(i, o.PerFile) == file; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("func %sf%d(s %s) %s {", l.Prefix, i, l.Type, l.Type))
				w.Open()
				if i == 0 {
					w.Line("return s")
				} else {
					w.Line(fmt.Sprintf("return %sf%d(%sf%d(s))", l.Prefix, i-1, l.Prefix, i-1))
				}
				w.Close()
				w.Line("}")
				if i < o.N {
					continue
				}
				w.Line("")
				w.Line(fmt.Sprintf("func %su0() {", l.Prefix))
				w.Open()
				pos := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("0, %sf%d(", l.Prefix, o.N))
				first := w.Tok(l.Source + "(")
				w.Tok("0)))")
				w.End()
				w.Tok(fmt.Sprintf("%sf%d(", l.Prefix, o.N))
				second := w.Tok(l.Source + "(")
				w.Tok("1))")
				w.End()
				w.Close()
				w.Line("}")
				sink[l.Name] = map[int]string{0: pos.At(name)}
				src[l.Name] = map[int]string{0: first.At(name), 1: second.At(name)}
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	sh, _ := ShapeByName("twice")
	run := goRun(lanes, sh.Sources(o.N), nil, func(l Lane) []string { return []string{l.Prefix + "u0()"} })
	srcs = append(srcs, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func, r.Source, r.Sink = l.Prefix+"u0", src[l.Name][r.SrcID], sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}
