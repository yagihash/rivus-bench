package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("go", "wide", goWide)
}

// goWide renders wide: C = N callers, each building its own value of the wide types W0..WD (F scalar fields a0.. and a `next` to the
// next level), writing source i into K slots, rebuilding the value R times, passing it through H shared hops and sinking the first own
// slot and the slot after the last. The
// types, setters, getters, rebuild functions and hops are in wide.go (goWideFile, written once for both lanes); the callers are the units.
func goWide(o Options) (Program, error) {
	sh, _ := ShapeByName("wide")
	sh = sh.WithKnobs(o.Knobs)
	ws := wideSize(o.Knobs)
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	type at struct {
		src  string
		sink [2]string
	}
	pos := map[string]at{}
	var srcs []Source
	s := ws.Slots()
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("func %su%d() {", l.Prefix, i))
				w.Open()
				src := goWideFill(w, l, ws, i, "")
				goWidePass(w, l, ws)
				own := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %sget_%d(w))", 2*i, l.Prefix, i%s))
				w.End()
				sib := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %sget_%d(w))", 2*i+1, l.Prefix, (i%s+ws.Filled)%s))
				w.End()
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(name), [2]string{own.At(name), sib.At(name)}}
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	run := goRun(lanes, o.N, nil, func(l Lane) (c []string) {
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("%su%d()", l.Prefix, i))
		}
		return
	})
	srcs = append(srcs, goWideFile(lanes, ws), Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID/2)
			r.Source = pos[fmt.Sprintf("%s-%d", l.Name, r.SrcID)].src
			r.Sink = pos[fmt.Sprintf("%s-%d", l.Name, r.SinkID/2)].sink[r.SinkID%2]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl, Slots: s}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// goWideFill writes the lines that build a new value and write source i into its K slots, and returns the position of the source. The
// value is left in the variable w; with into set (a chain to call) and one slot, the value goes there as one expression.
func goWideFill(w *Writer, l Lane, ws WideSize, i int, into string) (src Pos) {
	s := ws.Slots()
	p := i % s
	if ws.Filled == 1 {
		head, tail := "w := ", ""
		if into != "" {
			head, tail = into+"(", ")"
		}
		w.Tok(fmt.Sprintf("%s%sset_%d(%snew_wide(), ", head, l.Prefix, p, l.Prefix))
		src = w.Tok(l.Source + "(")
		w.Tok(fmt.Sprintf("%d))%s", i, tail))
		w.End()
		return src
	} // one source, written into every filled slot
	w.Tok("v := ")
	src = w.Tok(l.Source + "(")
	w.Tok(fmt.Sprintf("%d)", i))
	w.End()
	w.Line(fmt.Sprintf("w := %sset_%d(%snew_wide(), v)", l.Prefix, p, l.Prefix))
	for k := 1; k < ws.Filled; k++ {
		w.Line(fmt.Sprintf("w = %sset_%d(w, v)", l.Prefix, (p+k)%s))
	}
	if into != "" {
		w.Line(into + "(w)")
	}
	return src
}

// goWidePass writes the way of the value w before it is read: the rebuild functions, then the hops.
func goWidePass(w *Writer, l Lane, ws WideSize) {
	if ws.Rebuild > 0 {
		w.Line(fmt.Sprintf("w = %srebuild0(w)", l.Prefix))
	}
	w.Line(fmt.Sprintf("w = %shop0(w)", l.Prefix))
}

// goWideFile is wide.go: the level types, new_wide, a setter and a getter per slot and the hops, for each lane. Slot s is field s%F of
// level s/F; the setter writes it and returns the value, the getter reads it, a rebuild function reads every
// field of every level and builds a new value from them before it calls the next, the hops look at no field. It is the emitter of the wide
// value, kept apart from the callers so another shape can use it.
func goWideFile(lanes []Lane, ws WideSize) Source {
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	for _, l := range lanes {
		p, t := l.Prefix, l.Type
		for d := 0; d <= ws.Nest; d++ {
			w.Line("")
			w.Line(fmt.Sprintf("type %sW%d struct {", p, d))
			w.Open()
			pad := len(fmt.Sprintf("a%d", ws.Fields-1))
			if d < ws.Nest {
				pad = max(pad, len("next"))
			}
			for k := 0; k < ws.Fields; k++ {
				name := fmt.Sprintf("a%d", k)
				w.Line(name + strings.Repeat(" ", pad-len(name)+1) + t)
			}
			if d < ws.Nest {
				w.Line("next" + strings.Repeat(" ", pad-len("next")+1) + fmt.Sprintf("*%sW%d", p, d+1))
			}
			w.Close()
			w.Line("}")
		}
		lit := fmt.Sprintf("&%sW%d{}", p, ws.Nest)
		for d := ws.Nest - 1; d >= 0; d-- {
			lit = fmt.Sprintf("&%sW%d{next: %s}", p, d, lit)
		}
		w.Line("")
		w.Line(fmt.Sprintf("func %snew_wide() *%sW0 {", p, p))
		w.Open()
		w.Line("return " + lit)
		w.Close()
		w.Line("}")
		for s := 0; s < ws.Slots(); s++ {
			path := "w" + strings.Repeat(".next", s/ws.Fields) + fmt.Sprintf(".a%d", s%ws.Fields)
			w.Line("")
			w.Line(fmt.Sprintf("func %sset_%d(w *%sW0, v %s) *%sW0 {", p, s, p, t, p))
			w.Open()
			w.Line(path + " = v")
			w.Line("return w")
			w.Close()
			w.Line("}")
			w.Line("")
			goFunc(w, fmt.Sprintf("func %sget_%d(w *%sW0) %s", p, s, p, t), "return "+path)
		}
		for r := 0; r < ws.Rebuild; r++ {
			goRebuild(w, p, r, ws)
		}
		for h := 0; h < ws.Hops; h++ {
			w.Line("")
			body := "w"
			if h+1 < ws.Hops {
				body = fmt.Sprintf("%shop%d(w)", p, h+1)
			}
			w.Line(fmt.Sprintf("func %shop%d(w *%sW0) *%sW0 { return %s }", p, h, p, p, body))
		}
	}
	return Source{"wide.go", w.Bytes()}
}

// goFunc writes a function of one statement as gofmt does: on one line while the header and the statement are under 100 columns
// together (go/printer's funcBody allows 100, and counts the header one column longer than it is), else as a block.
func goFunc(w *Writer, head, stmt string) {
	if len(head)+len(stmt) < 100 {
		w.Line(head + " { " + stmt + " }")
		return
	}
	w.Line(head + " {")
	w.Open()
	w.Line(stmt)
	w.Close()
	w.Line("}")
}

// goRebuild writes rebuild_r: the copy constructor of the value, one assignment per field, the levels from the innermost out (w<d> is the
// old level d, n<d> the new one), then the next rebuild function.
func goRebuild(w *Writer, p string, r int, ws WideSize) {
	w.Line("")
	w.Line(fmt.Sprintf("func %srebuild%d(w *%sW0) *%sW0 {", p, r, p, p))
	w.Open()
	old := "w"
	for d := 1; d <= ws.Nest; d++ {
		w.Line(fmt.Sprintf("w%d := %s.next", d, old))
		old = fmt.Sprintf("w%d", d)
	}
	for d := ws.Nest; d >= 0; d-- {
		from := "w"
		if d > 0 {
			from = fmt.Sprintf("w%d", d)
		}
		next := ""
		if d < ws.Nest {
			next = fmt.Sprintf("next: n%d", d+1)
		}
		w.Line(fmt.Sprintf("n%d := &%sW%d{%s}", d, p, d, next))
		for k := 0; k < ws.Fields; k++ {
			w.Line(fmt.Sprintf("n%d.a%d = %s.a%d", d, k, from, k))
		}
	}
	res := "n0"
	if r+1 < ws.Rebuild {
		res = fmt.Sprintf("%srebuild%d(n0)", p, r+1)
	}
	w.Line("return " + res)
	w.Close()
	w.Line("}")
}
