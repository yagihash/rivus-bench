package scale

import "fmt"

func init() {
	RegisterShape("go", "chain", func(o Options) (Program, error) {
		if o.Pkgs > 1 {
			return goChainPkgs(o)
		}
		return goRing(o, "chain")
	})
	RegisterPkgs("go", "chain")
	RegisterShape("go", "scc", func(o Options) (Program, error) { return goRing(o, "scc") })
}

// goRing renders chain (PLAN §1.3) and scc (§1.4): N functions that call the next one (scc: the last calls the first), each
// recording the first parameter. The rows come from the shape's meaning table (ShapeTables); this file only places the tokens.
// All files are package main, so a call between files needs no import.
func goRing(o Options, name string) (Program, error) {
	shape, _ := ShapeByName(name)
	scc := name == "scc"
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	letter := "c" // c0 ... for chain, r0 ... for scc; the string lane has the prefix s_
	if scc {
		letter = "r"
	}
	fn := func(l Lane, i int) string { return fmt.Sprintf("%s%s%d", l.Prefix, letter, i) }
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	sinkFn := map[string]map[int]string{}  // lane -> sink id -> function that holds it
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	for _, l := range lanes {
		sinkPos[l.Name], sinkFn[l.Name], srcPos[l.Name] = map[int]string{}, map[int]string{}, map[int]string{}
	}
	var srcs []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		file := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				rec := func(id int, arg string) {
					p := w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, %s)", id, arg))
					w.End()
					sinkPos[l.Name][id], sinkFn[l.Name][id] = p.At(file), fn(l, i)
				}
				w.Line("")
				if scc {
					w.Line(fmt.Sprintf("func %s(x, y %s, n int) %s {", fn(l, i), l.Type, l.Type))
				} else {
					w.Line(fmt.Sprintf("func %s(x, y %s) {", fn(l, i), l.Type))
				}
				w.Open()
				rec(i, "x")
				switch {
				case scc:
					w.Line("if n > 0 {")
					w.Open()
					w.Line(fmt.Sprintf("return %s(x, y, n-1)", fn(l, (i+1)%o.N)))
					w.Close()
					w.Line("}")
					w.Line("return x")
				case i+1 < o.N:
					w.Line(fmt.Sprintf("%s(x, y)", fn(l, i+1)))
				default:
					rec(o.N, "y")
					w.Line(fmt.Sprintf("z := %s", l.Zero))
					w.Line(fmt.Sprintf("if %s {", l.Cond("x")))
					w.Open()
					w.Line("z = " + l.Lit)
					w.Close()
					w.Line("}")
					rec(o.N+1, "z")
				}
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	// run.go: the entry of each lane holds the two source calls (and, for scc, the sink of the returned value).
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	for _, l := range lanes {
		w.Line("")
		w.Line(fmt.Sprintf("func run_%s() {", l.Name))
		w.Open()
		src := func(k int) {
			srcPos[l.Name][k] = w.Tok(l.Source + "(").At("run.go")
			w.Tok(fmt.Sprintf("%d)", k))
		}
		if scc {
			sinkPos[l.Name][o.N] = w.Tok(l.Sink + "(").At("run.go")
			sinkFn[l.Name][o.N] = "run_" + l.Name
			w.Tok(fmt.Sprintf("%d, %s(", o.N, fn(l, 0)))
		} else {
			w.Tok(fn(l, 0) + "(")
		}
		src(0)
		w.Tok(", ")
		src(1)
		if scc {
			w.Tok(fmt.Sprintf(", %d))", o.N))
		} else {
			w.Tok(")")
		}
		w.End()
		w.Close()
		w.Line("}")
	}
	w.Line("")
	w.Line("var lanes = []lane{")
	w.Open()
	for _, l := range lanes {
		w.Line(fmt.Sprintf("{%q, 2, run_%s},", l.Name, l.Name))
	}
	w.Close()
	w.Line("}")
	srcs = append(srcs, Source{"bench.go", []byte(goBench)}, Source{"run.go", w.Bytes()}, mod)
	var rows []Flow
	for _, l := range lanes {
		for _, r := range shape.Rows(o.N, l.Name) {
			r.Func, r.Sink, r.Source = sinkFn[l.Name][r.SinkID], sinkPos[l.Name][r.SinkID], srcPos[l.Name][r.SrcID]
			rows = append(rows, r)
		}
	}
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: n * shape.Functions(o.N),
		Sources: n * shape.Sources(o.N), Sinks: n * shape.Sinks(o.N)}}}, nil
}
