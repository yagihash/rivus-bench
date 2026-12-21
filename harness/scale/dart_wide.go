package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("dart", "wide", dartWide) }

// dartWide renders wide as goWide does: C = N callers, each building its own value of the classes W0..WD, writing source i into one
// into K slots, rebuilding the value R times, passing it through H shared hops and sinking the first own slot and the slot after the
// last. The classes, setters, getters, rebuild functions and hops are
// in wide.dart (dartWideFile, written once for both lanes); the callers are the units.
func dartWide(o Options) (Program, error) {
	sh, _ := ShapeByName("wide")
	sh = sh.WithKnobs(o.Knobs)
	ws := wideSize(o.Knobs)
	lanes := dartLanes(o)
	type at struct {
		src  string
		sink [2]string
	}
	pos := map[string]at{}
	var srcs []Source
	s := ws.Slots()
	files := dartSplit(o.N, o.PerFile)
	for f := 0; f < files; f++ {
		name := dartUnitFile(f)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		w.Line("import 'wide.dart';")
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			for _, l := range lanes {
				p, q := i%s, (i%s+ws.Filled)%s
				w.Line("")
				w.Line(fmt.Sprintf("void %su%d() {", l.Prefix, i))
				w.Open()
				src := dartWideFill(w, l, ws, i, "")
				dartWidePass(w, l, ws)
				own := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %sget_%d(w));", 2*i, l.Prefix, p))
				w.End()
				sib := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %sget_%d(w));", 2*i+1, l.Prefix, q))
				w.End()
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(name), [2]string{own.At(name), sib.At(name)}}
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	srcs = append(srcs, dartWideFile(lanes, ws), Source{"bench.dart", []byte(dartBench)}, dartRun(files, lanes, o.N))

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

// dartWideFill writes the lines that build a new value and write source i into its K slots, as goWideFill, and returns the position of
// the source. The value is left in the variable w; with into set (a chain to call) it goes there.
func dartWideFill(w *Writer, l Lane, ws WideSize, i int, into string) (src Pos) {
	s := ws.Slots()
	p := i % s
	if ws.Filled == 1 {
		head, tail := "var w = ", ";"
		if into != "" {
			head, tail = into+"(", ");"
		}
		w.Tok(fmt.Sprintf("%s%sset_%d(%snew_wide(), ", head, l.Prefix, p, l.Prefix))
		src = w.Tok(l.Source + "(")
		w.Tok(fmt.Sprintf("%d))%s", i, tail))
		w.End()
		return src
	} // one source, written into every filled slot
	w.Tok("var v = ")
	src = w.Tok(l.Source + "(")
	w.Tok(fmt.Sprintf("%d);", i))
	w.End()
	w.Line(fmt.Sprintf("var w = %sset_%d(%snew_wide(), v);", l.Prefix, p, l.Prefix))
	for k := 1; k < ws.Filled; k++ {
		w.Line(fmt.Sprintf("w = %sset_%d(w, v);", l.Prefix, (p+k)%s))
	}
	if into != "" {
		w.Line(into + "(w);")
	}
	return src
}

// dartWidePass writes the way of the value w before it is read: the rebuild functions, then the hops.
func dartWidePass(w *Writer, l Lane, ws WideSize) {
	if ws.Rebuild > 0 {
		w.Line(fmt.Sprintf("w = %srebuild0(w);", l.Prefix))
	}
	w.Line(fmt.Sprintf("w = %shop0(w);", l.Prefix))
}

// dartWideFile is wide.dart: the level classes (a `next` is made with its object, so there is no null), new_wide, a setter and a getter
// per slot, the rebuild functions and the hops, for each lane. It is the emitter of the wide value, kept apart from the callers so another shape can use it.
func dartWideFile(lanes []Lane, ws WideSize) Source {
	w := &Writer{Indent: "  "}
	for _, l := range lanes {
		p, t := l.Prefix, l.Type
		for d := 0; d <= ws.Nest; d++ {
			if w.Lines() > 0 {
				w.Line("")
			}
			w.Line(fmt.Sprintf("class %sW%d {", p, d))
			w.Open()
			for k := 0; k < ws.Fields; k++ {
				w.Line(fmt.Sprintf("%s a%d = %s;", t, k, l.Zero))
			}
			if d < ws.Nest {
				w.Line(fmt.Sprintf("%[1]sW%[2]d next = %[1]sW%[2]d();", p, d+1))
			}
			w.Close()
			w.Line("}")
		}
		w.Line("")
		w.Line(fmt.Sprintf("%sW0 %snew_wide() => %sW0();", p, p, p))
		for s := 0; s < ws.Slots(); s++ {
			path := "w" + strings.Repeat(".next", s/ws.Fields) + fmt.Sprintf(".a%d", s%ws.Fields)
			w.Line("")
			w.Line(fmt.Sprintf("%sW0 %sset_%d(%sW0 w, %s v) {", p, p, s, p, t))
			w.Open()
			w.Line(path + " = v;")
			w.Line("return w;")
			w.Close()
			w.Line("}")
			w.Line("")
			w.Line(fmt.Sprintf("%s %sget_%d(%sW0 w) => %s;", t, p, s, p, path))
		}
		for r := 0; r < ws.Rebuild; r++ {
			dartRebuild(w, p, r, ws)
		}
		for h := 0; h < ws.Hops; h++ {
			w.Line("")
			body := "w"
			if h+1 < ws.Hops {
				body = fmt.Sprintf("%shop%d(w)", p, h+1)
			}
			w.Line(fmt.Sprintf("%sW0 %shop%d(%sW0 w) => %s;", p, p, h, p, body))
		}
	}
	return Source{"wide.dart", w.Bytes()}
}

// dartRebuild writes rebuild_r as goRebuild does: the levels of the old value (w<d>) are copied, one assignment per field, into new
// objects (n<d>, made by the constructors) from the innermost out, then the next rebuild function is called.
func dartRebuild(w *Writer, p string, r int, ws WideSize) {
	w.Line("")
	w.Line(fmt.Sprintf("%sW0 %srebuild%d(%sW0 w) {", p, p, r, p))
	w.Open()
	old := "w"
	for d := 1; d <= ws.Nest; d++ {
		w.Line(fmt.Sprintf("var w%d = %s.next;", d, old))
		old = fmt.Sprintf("w%d", d)
	}
	for d := ws.Nest; d >= 0; d-- {
		from := "w"
		if d > 0 {
			from = fmt.Sprintf("w%d", d)
		}
		w.Line(fmt.Sprintf("var n%d = %sW%d();", d, p, d))
		if d < ws.Nest {
			w.Line(fmt.Sprintf("n%d.next = n%d;", d, d+1))
		}
		for k := 0; k < ws.Fields; k++ {
			w.Line(fmt.Sprintf("n%d.a%d = %s.a%d;", d, k, from, k))
		}
	}
	res := "n0"
	if r+1 < ws.Rebuild {
		res = fmt.Sprintf("%srebuild%d(n0)", p, r+1)
	}
	w.Line("return " + res + ";")
	w.Close()
	w.Line("}")
}
