package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("rust", "wide", rustWide) }

// rustWide renders wide as goWide does: C = N callers, each building its own value of the structs W0..WD, writing source i into one
// into K slots, rebuilding the value R times, passing it through H shared hops and sinking the first own slot and the slot after the
// last. The value is owned and moved through the setter, the rebuild functions and the hops, and borrowed by the getters. The structs,
// setters, getters, rebuild functions and hops are in wide.rs (rustWideFile, written once
// for both lanes); the callers are the units.
func rustWide(o Options) (Program, error) {
	sh, _ := ShapeByName("wide")
	sh = sh.WithKnobs(o.Knobs)
	ws := wideSize(o.Knobs)
	lanes := rustLanes(o)
	type at struct {
		src  string
		sink [2]string
	}
	pos := map[string]at{}
	calls := map[string][]string{}
	var srcs []Source
	s := ws.Slots()
	files := rustFiles(o.N, o.PerFile)
	for f := 0; f < files; f++ {
		name := rustFile(f)
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		w.Line("use crate::wide::*;")
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			for _, l := range lanes {
				p, q := i%s, (i%s+ws.Filled)%s
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su%d() {", l.Prefix, i))
				w.Open()
				src := rustWideFill(w, l, ws, i, "")
				rustWidePass(w, l, ws)
				own := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %s%sget_%d(&w));", 2*i, ampOf(l), l.Prefix, p))
				w.End()
				sib := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %s%sget_%d(&w));", 2*i+1, ampOf(l), l.Prefix, q))
				w.End()
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(name), [2]string{own.At(name), sib.At(name)}}
				calls[l.Name] = append(calls[l.Name], fmt.Sprintf("crate::%s::%su%d()", rustMod(f), l.Prefix, i))
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	var mods []string
	for f := 0; f < files; f++ {
		mods = append(mods, rustMod(f))
	}
	sources := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		sources[l.Name] = o.N
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID/2)
			r.Source = pos[fmt.Sprintf("%s-%d", l.Name, r.SrcID)].src
			r.Sink = pos[fmt.Sprintf("%s-%d", l.Name, r.SinkID/2)].sink[r.SinkID%2]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustWideFile(lanes, ws), rustRun(calls, sources))
	srcs = append(srcs, rustSupportMods(append(mods, "wide"))...)
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl, Slots: s}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustWideFill writes the lines that build a new value and write source i into its K slots, as goWideFill, and returns the position of
// the source. The value is left in the variable w; with into set (a chain to call) it goes there.
func rustWideFill(w *Writer, l Lane, ws WideSize, i int, into string) (src Pos) {
	s := ws.Slots()
	p := i % s
	if ws.Filled == 1 {
		head, tail := "let w = ", ";"
		if into != "" {
			head, tail = into+"(", ");"
		}
		w.Tok(fmt.Sprintf("%s%sset_%d(%snew_wide(), ", head, l.Prefix, p, l.Prefix))
		src = w.Tok(l.Source + "(")
		w.Tok(fmt.Sprintf("%d))%s", i, tail))
		w.End()
		return src
	} // one source, written into every filled slot (a String is cloned for each)
	arg := "v"
	if l.Name == "string" {
		arg = "v.clone()"
	}
	w.Tok("let v = ")
	src = w.Tok(l.Source + "(")
	w.Tok(fmt.Sprintf("%d);", i))
	w.End()
	w.Line(fmt.Sprintf("let w = %sset_%d(%snew_wide(), %s);", l.Prefix, p, l.Prefix, arg))
	for k := 1; k < ws.Filled; k++ {
		w.Line(fmt.Sprintf("let w = %sset_%d(w, %s);", l.Prefix, (p+k)%s, arg))
	}
	if into != "" {
		w.Line(into + "(w);")
	}
	return src
}

// rustWidePass writes the way of the value w before it is read: the rebuild functions, then the hops.
func rustWidePass(w *Writer, l Lane, ws WideSize) {
	if ws.Rebuild > 0 {
		w.Line(fmt.Sprintf("let w = %srebuild0(w);", l.Prefix))
	}
	w.Line(fmt.Sprintf("let w = %shop0(w);", l.Prefix))
}

// rustWideFile is wide.rs: the level structs (a `next` is a Box, made with its struct), new_wide, a setter and a getter per slot,
// the rebuild functions and the hops, for each lane. new_wide makes one level per line from the innermost out, so no nesting knob deepens an expression. It is
// the emitter of the wide value, kept apart from the callers so another shape can use it.
func rustWideFile(lanes []Lane, ws WideSize) Source {
	w := &Writer{Indent: "    "}
	for _, l := range lanes {
		p, t := l.Prefix, l.Type
		empty, clone := l.Zero, ""
		if l.Name == "string" {
			empty, clone = "String::new()", ".clone()"
		}
		for d := 0; d <= ws.Nest; d++ {
			if w.Lines() > 0 {
				w.Line("")
			}
			w.Line(fmt.Sprintf("pub struct %sW%d {", p, d))
			w.Open()
			for k := 0; k < ws.Fields; k++ {
				w.Line(fmt.Sprintf("pub a%d: %s,", k, t))
			}
			if d < ws.Nest {
				w.Line(fmt.Sprintf("pub next: Box<%sW%d>,", p, d+1))
			}
			w.Close()
			w.Line("}")
		}
		w.Line("")
		w.Line(fmt.Sprintf("pub fn %snew_wide() -> %sW0 {", p, p))
		w.Open()
		for d := ws.Nest; d >= 0; d-- {
			var fs []string
			for k := 0; k < ws.Fields; k++ {
				fs = append(fs, fmt.Sprintf("a%d: %s", k, empty))
			}
			if d < ws.Nest {
				fs = append(fs, fmt.Sprintf("next: Box::new(w%d)", d+1))
			}
			w.Line(fmt.Sprintf("let w%d = %sW%d { %s };", d, p, d, strings.Join(fs, ", ")))
		}
		w.Line("w0")
		w.Close()
		w.Line("}")
		for s := 0; s < ws.Slots(); s++ {
			path := "w" + strings.Repeat(".next", s/ws.Fields) + fmt.Sprintf(".a%d", s%ws.Fields)
			w.Line("")
			w.Line(fmt.Sprintf("pub fn %sset_%d(mut w: %sW0, v: %s) -> %sW0 {", p, s, p, t, p))
			w.Open()
			w.Line(path + " = v;")
			w.Line("w")
			w.Close()
			w.Line("}")
			w.Line("")
			w.Line(fmt.Sprintf("pub fn %sget_%d(w: &%sW0) -> %s { %s%s }", p, s, p, t, path, clone))
		}
		for r := 0; r < ws.Rebuild; r++ {
			rustRebuild(w, p, clone, r, ws)
		}
		for h := 0; h < ws.Hops; h++ {
			w.Line("")
			body := "w"
			if h+1 < ws.Hops {
				body = fmt.Sprintf("%shop%d(w)", p, h+1)
			}
			w.Line(fmt.Sprintf("pub fn %shop%d(w: %sW0) -> %sW0 { %s }", p, h, p, p, body))
		}
	}
	return Source{"wide.rs", w.Bytes()}
}

// rustRebuild writes rebuild_r as goRebuild does: the levels of the old value (w<d>, borrowed) are copied, one line per field, into new
// structs (n<d>, a new Box per level) from the innermost out, then the next rebuild function is called.
func rustRebuild(w *Writer, p, clone string, r int, ws WideSize) {
	w.Line("")
	w.Line(fmt.Sprintf("pub fn %srebuild%d(w: %sW0) -> %sW0 {", p, r, p, p))
	w.Open()
	old := "w"
	for d := 1; d <= ws.Nest; d++ {
		w.Line(fmt.Sprintf("let w%d = &%s.next;", d, old))
		old = fmt.Sprintf("w%d", d)
	}
	for d := ws.Nest; d >= 0; d-- {
		from := "w"
		if d > 0 {
			from = fmt.Sprintf("w%d", d)
		}
		w.Line(fmt.Sprintf("let n%d = %sW%d {", d, p, d))
		w.Open()
		for k := 0; k < ws.Fields; k++ {
			w.Line(fmt.Sprintf("a%d: %s.a%d%s,", k, from, k, clone))
		}
		if d < ws.Nest {
			w.Line(fmt.Sprintf("next: Box::new(n%d),", d+1))
		}
		w.Close()
		w.Line("};")
	}
	res := "n0"
	if r+1 < ws.Rebuild {
		res = fmt.Sprintf("%srebuild%d(n0)", p, r+1)
	}
	w.Line(res)
	w.Close()
	w.Line("}")
}
