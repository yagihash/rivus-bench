package scale

import (
	"fmt"
	"sort"
)

func init() {
	RegisterShape("dart", "chain", func(o Options) (Program, error) { return dartRing(o, "chain") })
	RegisterShape("dart", "scc", func(o Options) (Program, error) { return dartRing(o, "scc") })
}

// dartRing renders chain (PLAN §1.3) and scc (§1.4): N functions that call the next one (scc: the last calls the first), each
// recording the first parameter. The rows come from the shape's meaning table (ShapeTables); this file only places the tokens.
func dartRing(o Options, name string) (Program, error) {
	shape, _ := ShapeByName(name)
	scc := name == "scc"
	lanes := dartLanes(o)
	files := dartSplit(o.N, o.PerFile)
	next := func(i int) int { // the unit that unit i calls, or -1
		if i+1 < o.N {
			return i + 1
		}
		if scc {
			return 0
		}
		return -1
	}
	letter := "c" // c0 ... for chain, r0 ... for scc; the string lane has the prefix s_
	if scc {
		letter = "r"
	}
	fn := func(l Lane, i int) string { return fmt.Sprintf("%s%s%d", l.Prefix, letter, i) }
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	sinkFn := map[string]map[int]string{}  // lane -> sink id -> function that holds it
	for _, l := range lanes {
		sinkPos[l.Name], sinkFn[l.Name] = map[int]string{}, map[int]string{}
	}
	var srcs []Source
	for f := 0; f < files; f++ {
		file := dartUnitFile(f)
		lo, hi := f*o.PerFile, min(o.N, (f+1)*o.PerFile)
		deps := map[int]bool{}
		for i := lo; i < hi; i++ {
			if j := next(i); j >= 0 && j/o.PerFile != f {
				deps[j/o.PerFile] = true
			}
		}
		var order []int
		for d := range deps {
			order = append(order, d)
		}
		sort.Ints(order)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		for _, d := range order {
			w.Line(fmt.Sprintf("import '%s';", dartUnitFile(d)))
		}
		for i := lo; i < hi; i++ {
			for _, l := range lanes {
				rec := func(id int, arg string) {
					p := w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, %s);", id, arg))
					w.End()
					sinkPos[l.Name][id], sinkFn[l.Name][id] = p.At(file), fn(l, i)
				}
				w.Line("")
				if scc {
					w.Line(fmt.Sprintf("%s %s(%s x, %s y, int n) {", l.Type, fn(l, i), l.Type, l.Type))
				} else {
					w.Line(fmt.Sprintf("void %s(%s x, %s y) {", fn(l, i), l.Type, l.Type))
				}
				w.Open()
				rec(i, "x")
				j := next(i)
				switch {
				case scc:
					w.Line(fmt.Sprintf("if (n > 0) return %s(x, y, n - 1);", fn(l, j)))
					w.Line("return x;")
				case j >= 0:
					w.Line(fmt.Sprintf("%s(x, y);", fn(l, j)))
				default:
					rec(o.N, "y")
					w.Line(fmt.Sprintf("final z = %s ? %s : %s;", l.Cond("x"), l.Lit, l.Zero))
					rec(o.N+1, "z")
				}
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	// run.dart: the entry of each lane holds the two source calls (and, for scc, the sink of the returned value).
	srcPos := map[string]map[int]string{}
	w := &Writer{Indent: "  "}
	w.Line("import 'bench.dart';")
	for f := 0; f < files; f++ {
		w.Line(fmt.Sprintf("import '%s';", dartUnitFile(f)))
	}
	w.Line("")
	has := map[string]bool{}
	for _, l := range lanes {
		has[l.Name] = true
		srcPos[l.Name] = map[int]string{}
	}
	for _, n := range []string{"int", "string"} {
		c := 0
		if has[n] {
			c = 2
		}
		w.Line(fmt.Sprintf("const %sSources = %d;", n, c))
	}
	for _, l := range []Lane{DartInt, DartString} {
		w.Line("")
		w.Line(fmt.Sprintf("void run_%s() {", l.Name))
		w.Open()
		if has[l.Name] {
			src := func(k int) {
				srcPos[l.Name][k] = w.Tok(l.Source + "(").At("run.dart")
				w.Tok(fmt.Sprintf("%d)", k))
			}
			if scc {
				sinkPos[l.Name][o.N] = w.Tok(l.Sink + "(").At("run.dart")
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
			w.Tok(";")
			w.End()
		}
		w.Close()
		w.Line("}")
	}
	srcs = append(srcs, Source{"bench.dart", []byte(dartBench)}, Source{"run.dart", w.Bytes()})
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
