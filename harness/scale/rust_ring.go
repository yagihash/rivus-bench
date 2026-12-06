package scale

import "fmt"

func init() {
	RegisterShape("rust", "chain", func(o Options) (Program, error) { return rustRing(o, "chain") })
	RegisterShape("rust", "scc", func(o Options) (Program, error) { return rustRing(o, "scc") })
}

// rustRing renders chain (PLAN §1.3) and scc (§1.4): N functions that call the next one (scc: the last calls the first), each
// recording the first parameter. The rows come from the shape's meaning table (ShapeTables); this file only places the tokens.
// Calls are always written with the module path (`crate::u0001::c1(x, y)`); the string lane takes `&str`.
func rustRing(o Options, name string) (Program, error) {
	shape, _ := ShapeByName(name)
	scc := name == "scc"
	lanes := rustLanes(o)
	files := rustFiles(o.N, o.PerFile)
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
	param := func(l Lane) string { // type of a parameter
		if l.Name == "string" {
			return "&str"
		}
		return l.Type
	}
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	sinkFn := map[string]map[int]string{}  // lane -> sink id -> function that holds it
	for _, l := range lanes {
		sinkPos[l.Name], sinkFn[l.Name] = map[int]string{}, map[int]string{}
	}
	var srcs []Source
	for f := 0; f < files; f++ {
		file := rustFile(f)
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		for i := f * o.PerFile; i < o.N && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				rec := func(id int, arg string) {
					p := w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, %s);", id, arg))
					w.End()
					sinkPos[l.Name][id], sinkFn[l.Name][id] = p.At(file), fn(l, i)
				}
				w.Line("")
				if scc {
					w.Line(fmt.Sprintf("pub fn %s(x: %s, y: %s, n: i64) -> %s {", fn(l, i), param(l), param(l), l.Type))
				} else {
					w.Line(fmt.Sprintf("pub fn %s(x: %s, y: %s) {", fn(l, i), param(l), param(l)))
				}
				w.Open()
				rec(i, "x")
				j := next(i)
				callee := ""
				if j >= 0 {
					callee = fmt.Sprintf("crate::%s::%s", rustMod(rustUnitFile(j, o.PerFile)), fn(l, j))
				}
				switch {
				case scc:
					w.Line(fmt.Sprintf("if n > 0 { return %s(x, y, n - 1); }", callee))
					if l.Name == "string" {
						w.Line("x.to_string()")
					} else {
						w.Line("x")
					}
				case j >= 0:
					w.Line(fmt.Sprintf("%s(x, y);", callee))
				default:
					rec(o.N, "y")
					w.Line(fmt.Sprintf("let z = if %s { %s } else { %s };", l.Cond("x"), l.Lit, l.Zero))
					rec(o.N+1, "z")
				}
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	// run.rs: the entry of each lane holds the two source calls (and, for scc, the sink of the returned value).
	srcPos := map[string]map[int]string{}
	has := map[string]bool{}
	for _, l := range lanes {
		has[l.Name] = true
		srcPos[l.Name] = map[int]string{}
	}
	w := &Writer{Indent: "    "}
	w.Line(rustUses(lanes))
	w.Line("")
	for _, n := range []string{"int", "string"} {
		c := 0
		if has[n] {
			c = 2
		}
		w.Line(fmt.Sprintf("pub const SOURCES_%s: i64 = %d;", map[string]string{"int": "INT", "string": "STRING"}[n], c))
	}
	for _, l := range []Lane{rustInt, rustString} {
		w.Line("")
		w.Line(fmt.Sprintf("pub fn run_%s() {", l.Name))
		w.Open()
		if has[l.Name] {
			amp := ""
			if l.Name == "string" {
				amp = "&"
			}
			src := func(k int) {
				w.Tok(amp)
				srcPos[l.Name][k] = w.Tok(l.Source + "(").At("run.rs")
				w.Tok(fmt.Sprintf("%d)", k))
			}
			entry := fmt.Sprintf("crate::%s::%s(", rustMod(0), fn(l, 0))
			if scc {
				sinkPos[l.Name][o.N] = w.Tok(l.Sink + "(").At("run.rs")
				sinkFn[l.Name][o.N] = "run_" + l.Name
				ret := ""
				if l.Name == "string" {
					ret = "&"
				}
				w.Tok(fmt.Sprintf("%d, %s%s", o.N, ret, entry))
			} else {
				w.Tok(entry)
			}
			src(0)
			w.Tok(", ")
			src(1)
			if scc {
				w.Tok(fmt.Sprintf(", %d));", o.N))
			} else {
				w.Tok(");")
			}
			w.End()
		}
		w.Close()
		w.Line("}")
	}
	sup := rustSupport(files)
	srcs = append(srcs, sup...)
	srcs = append(srcs, Source{"run.rs", w.Bytes()})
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
