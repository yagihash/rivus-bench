package scale

import "fmt"

func init() {
	RegisterShape("go", "callsites", goCallsites)
}

// goCallsites renders callsites (PLAN §1.5): one helper that returns its argument, and N units, unit i sinking the helper's result
// of source i. Each unit holds the function of every lane; the helper and the entries are in run.go.
func goCallsites(o Options) (Program, error) {
	shape, _ := ShapeByName("callsites")
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	type at struct{ src, sink string }
	pos := map[string]at{} // lane-i -> the source and sink tokens of unit i
	files := goFiles(o.N, o.PerFile)
	var srcs []Source
	for f := 0; f < files; f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("func %su%d() {", l.Prefix, i))
				w.Open()
				sink := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %sid(", i, l.Prefix))
				src := w.Tok(l.Source + "(")
				w.Tok(fmt.Sprintf("%d)))", i))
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
		helpers = append(helpers, fmt.Sprintf("func %sid(x %s) %s { return x }", l.Prefix, l.Type, l.Type))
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
			// a row's source is source r.SrcID's token and its sink is sink r.SinkID's token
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
