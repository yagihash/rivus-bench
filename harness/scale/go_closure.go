package scale

import "fmt"

func init() {
	RegisterShape("go", "closure", goClosure)
}

// goClosure renders closure (PLAN §1.8): one helper apply(f, x) that calls f(x), and N units; unit i captures source i in a local,
// makes a closure that adds it to its argument and passes the closure to apply. The helper is in run.go. The closure's step is the
// lane's Step (x + k; for strings, concatenation of the two).
func goClosure(o Options) (Program, error) {
	shape, _ := ShapeByName("closure")
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	type at struct{ src, sink string }
	pos := map[string]at{}
	var srcs []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("func %su%d() {", l.Prefix, i))
				w.Open()
				w.Tok("k := ")
				src := w.Tok(l.Source + "(")
				w.Tok(fmt.Sprintf("%d)", i))
				w.End()
				w.Line(fmt.Sprintf("f := func(x %s) %s { return x + k }", l.Type, l.Type))
				sink := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %sapply(f, %s))", i, l.Prefix, l.Lit))
				w.End()
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(name), sink.At(name)}
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	var helpers []string
	for _, l := range lanes {
		helpers = append(helpers, fmt.Sprintf("func %sapply(f func(%s) %s, x %s) %s { return f(x) }", l.Prefix, l.Type, l.Type, l.Type, l.Type))
	}
	run := goRun(lanes, o.N, helpers, func(l Lane) (c []string) {
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("%su%d()", l.Prefix, i))
		}
		return
	})
	srcs = append(srcs, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range shape.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID)
			r.Source = pos[fmt.Sprintf("%s-%d", l.Name, r.SrcID)].src
			r.Sink = pos[fmt.Sprintf("%s-%d", l.Name, r.SinkID)].sink
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: shape.Functions(o.N) * nl, Types: shape.Types(o.N) * nl, Sources: shape.Sources(o.N) * nl, Sinks: shape.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}
