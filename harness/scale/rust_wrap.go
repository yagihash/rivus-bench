package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("rust", "wrap", func(o Options) (Program, error) {
		if o.wrapWide() {
			return rustWrap(o, rustWrapWide(wideSize(o.Knobs)))
		}
		return rustWrap(o, rustWrapLane)
	})
}

// rustWrapArg is what the request of wrap is, as goWrapArg: its type, the empty request that drop passes on, the body of unit i, which
// calls the chain around handler i with a request that holds source i, and the body of handler i of one kind, which records one sink.
// Both bodies return the position of their token. param, files and slots are as in goWrapArg.
type rustWrapArg struct {
	typ, empty func(l Lane) string
	param      func(kind int) string
	files      func(lanes []Lane) []Source
	slots      int
	send       func(w *Writer, l Lane, chain string, i int) Pos
	take       func(w *Writer, l Lane, kind, i int) Pos
}

// rustWrapLane is the request that is one value of the lane.
var rustWrapLane = rustWrapArg{
	typ: func(l Lane) string { return l.Type },
	empty: func(l Lane) string {
		if l.Name == "string" {
			return "String::new()"
		}
		return l.Zero
	},
	param: func(kind int) string {
		if kind == WrapConst {
			return "_"
		}
		return "r"
	},
	files: func([]Lane) []Source { return nil },
	send: func(w *Writer, l Lane, chain string, i int) Pos {
		w.Tok(chain + "(")
		src := w.Tok(l.Source + "(")
		w.Tok(fmt.Sprintf("%d));", i))
		w.End()
		return src
	},
	take: func(w *Writer, l Lane, kind, i int) Pos {
		v := ampOf(l) + "r"
		if kind == WrapConst {
			v = l.Lit
		}
		sink := w.Tok(l.Sink + "(")
		w.Tok(fmt.Sprintf("%d, %s);", i, v))
		w.End()
		return sink
	},
}

// rustWrapWide is the request that is a wide value (-wrap-arg wide), as goWrapWide: the value is owned and moved down the chain.
func rustWrapWide(ws WideSize) rustWrapArg {
	return rustWrapArg{
		typ:   func(l Lane) string { return l.Prefix + "W0" },
		empty: func(l Lane) string { return l.Prefix + "new_wide()" },
		param: func(int) string { return "w" },
		files: func(lanes []Lane) []Source { return []Source{rustWideFile(lanes, ws)} },
		slots: ws.Slots(),
		send: func(w *Writer, l Lane, chain string, i int) Pos {
			return rustWideFill(w, l, ws, i, chain)
		},
		take: func(w *Writer, l Lane, kind, i int) Pos {
			slot := i % ws.Slots()
			if kind == WrapConst {
				slot = (slot + ws.Filled) % ws.Slots()
			} else {
				rustWidePass(w, l, ws)
			}
			sink := w.Tok(l.Sink + "(")
			w.Tok(fmt.Sprintf("%d, %s%sget_%d(&w));", i, ampOf(l), l.Prefix, slot))
			w.End()
			return sink
		},
	}
}

// rustWrap renders wrap as goWrap does: unit i is u<i>, which calls build0 (cbuild0 for a cut handler) around the boxed handler h<i> with
// the request. The wrappers and builders are in wrap.rs (rustWrapFile, written once for both lanes); the handlers and units are in the
// unit files.
func rustWrap(o Options, arg rustWrapArg) (Program, error) {
	sh := wrapOf(o)
	lanes := rustLanes(o)
	type at struct{ src, sink string }
	pos := map[string]at{}
	calls := map[string][]string{}
	var srcs []Source
	var mods []string
	extra := arg.files(lanes)
	for f := 0; f < rustFiles(o.N, o.PerFile); f++ {
		name := rustFile(f)
		mods = append(mods, rustMod(f))
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		for _, x := range extra {
			w.Line("use crate::" + strings.TrimSuffix(x.Name, ".rs") + "::*;")
		}
		w.Line("use crate::wrap::*;")
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			for _, l := range lanes {
				p, kind := l.Prefix, WrapKind(i)
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %sh%d(%s: %s) {", p, i, arg.param(kind), arg.typ(l)))
				w.Open()
				sink := arg.take(w, l, kind, i)
				w.Close()
				w.Line("}")
				build := "build0"
				if kind == WrapCut {
					build = "cbuild0"
				}
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su%d() {", p, i))
				w.Open()
				src := arg.send(w, l, fmt.Sprintf("%s%s(Box::new(%sh%d))", p, build, p, i), i)
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(name), sink.At(name)}
				calls[l.Name] = append(calls[l.Name], fmt.Sprintf("crate::%s::%su%d()", rustMod(f), p, i))
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	sources := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		sources[l.Name] = o.N
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%sh%d", l.Prefix, r.SinkID)
			r.Source = pos[fmt.Sprintf("%s-%d", l.Name, r.SrcID)].src
			r.Sink = pos[fmt.Sprintf("%s-%d", l.Name, r.SinkID)].sink
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustWrapFile(lanes, o.Knobs.Knob("levels"), arg), rustRun(calls, sources))
	for _, x := range extra {
		mods = append(mods, strings.TrimSuffix(x.Name, ".rs"))
	}
	srcs = append(srcs, extra...)
	srcs = append(srcs, rustSupportMods(append(mods, "wrap"))...)
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl, Slots: arg.slots}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustWrapFile is wrap.rs, as goWrapFile: for each lane the handler type (a boxed function value), the wrappers wrap0 ... wrap(L-1), drop
// (which passes the empty request on, not the one it got), and the builders build<k> and cbuild<k>, where cbuild has drop at level L/2.
// CALLS is only there so a wrapper does something of its own.
func rustWrapFile(lanes []Lane, levels int, arg rustWrapArg) Source {
	w := &Writer{Indent: "    "}
	w.Line("use std::sync::atomic::{AtomicUsize, Ordering};")
	for _, x := range arg.files(lanes) {
		w.Line("use crate::" + strings.TrimSuffix(x.Name, ".rs") + "::*;")
	}
	w.Line("")
	w.Line("static CALLS: AtomicUsize = AtomicUsize::new(0);")
	for _, l := range lanes {
		p, t := l.Prefix, arg.typ(l)
		w.Line("")
		w.Line(fmt.Sprintf("pub type %sHandler = Box<dyn Fn(%s)>;", p, t))
		wrapper := func(name, param string, body ...string) {
			w.Line("")
			w.Line(fmt.Sprintf("pub fn %[1]s(next: %[2]sHandler) -> %[2]sHandler {", name, p))
			w.Open()
			w.Line(fmt.Sprintf("Box::new(move |%s: %s| {", param, t))
			w.Open()
			for _, b := range body {
				w.Line(b)
			}
			w.Close()
			w.Line("})")
			w.Close()
			w.Line("}")
		}
		for k := 0; k < levels; k++ {
			wrapper(fmt.Sprintf("%swrap%d", p, k), "r", "CALLS.fetch_add(1, Ordering::Relaxed);", "next(r);")
		}
		wrapper(p+"drop", "_", fmt.Sprintf("next(%s);", arg.empty(l)))
		for _, b := range []struct {
			name string
			cut  int // the level that drops the request; -1 for none
		}{{p + "build", -1}, {p + "cbuild", levels / 2}} {
			for k := 0; k < levels; k++ {
				level := fmt.Sprintf("%swrap%d", p, k)
				if k == b.cut {
					level = p + "drop"
				}
				inner := "h"
				if k+1 < levels {
					inner = fmt.Sprintf("%s%d(h)", b.name, k+1)
				}
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %[2]s%[3]d(h: %[1]sHandler) -> %[1]sHandler { %[4]s(%[5]s) }", p, b.name, k, level, inner))
			}
		}
	}
	return Source{"wrap.rs", w.Bytes()}
}
