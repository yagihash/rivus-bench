package scale

import "fmt"

func init() {
	RegisterShape("dart", "wrap", func(o Options) (Program, error) {
		if o.wrapWide() {
			return dartWrap(o, dartWrapWide(wideSize(o.Knobs)))
		}
		return dartWrap(o, dartWrapLane)
	})
}

// dartWrapArg is what the request of wrap is, as goWrapArg: its type, the empty request that drop passes on, the body of unit i, which
// calls the chain around handler i with a request that holds source i, and the body of handler i of one kind, which records one sink.
// Both bodies return the position of their token. param, files and slots are as in goWrapArg.
type dartWrapArg struct {
	typ, empty func(l Lane) string
	param      func(kind int) string
	files      func(lanes []Lane) []Source
	slots      int
	send       func(w *Writer, l Lane, chain string, i int) Pos
	take       func(w *Writer, l Lane, kind, i int) Pos
}

// dartWrapLane is the request that is one value of the lane.
var dartWrapLane = dartWrapArg{
	typ:   func(l Lane) string { return l.Type },
	empty: func(l Lane) string { return l.Zero },
	param: func(int) string { return "r" },
	files: func([]Lane) []Source { return nil },
	send: func(w *Writer, l Lane, chain string, i int) Pos {
		w.Tok(chain + "(")
		src := w.Tok(l.Source + "(")
		w.Tok(fmt.Sprintf("%d));", i))
		w.End()
		return src
	},
	take: func(w *Writer, l Lane, kind, i int) Pos {
		v := "r"
		if kind == WrapConst {
			v = l.Lit
		}
		sink := w.Tok(l.Sink + "(")
		w.Tok(fmt.Sprintf("%d, %s);", i, v))
		w.End()
		return sink
	},
}

// dartWrapWide is the request that is a wide value (-wrap-arg wide), as goWrapWide.
func dartWrapWide(ws WideSize) dartWrapArg {
	return dartWrapArg{
		typ:   func(l Lane) string { return l.Prefix + "W0" },
		empty: func(l Lane) string { return l.Prefix + "new_wide()" },
		param: func(int) string { return "w" },
		files: func(lanes []Lane) []Source { return []Source{dartWideFile(lanes, ws)} },
		slots: ws.Slots(),
		send: func(w *Writer, l Lane, chain string, i int) Pos {
			return dartWideFill(w, l, ws, i, chain)
		},
		take: func(w *Writer, l Lane, kind, i int) Pos {
			slot := i % ws.Slots()
			if kind == WrapConst {
				slot = (slot + ws.Filled) % ws.Slots()
			} else {
				dartWidePass(w, l, ws)
			}
			sink := w.Tok(l.Sink + "(")
			w.Tok(fmt.Sprintf("%d, %sget_%d(w));", i, l.Prefix, slot))
			w.End()
			return sink
		},
	}
}

// dartWrap renders wrap as goWrap does: unit i is u<i>, which calls build0 (cbuild0 for a cut handler) around the handler h<i> with the
// request. The wrappers and builders are in wrap.dart (dartWrapFile, written once for both lanes); the handlers and units are in the unit
// files.
func dartWrap(o Options, arg dartWrapArg) (Program, error) {
	sh := wrapOf(o)
	lanes := dartLanes(o)
	type at struct{ src, sink string }
	pos := map[string]at{}
	var srcs []Source
	files := dartSplit(o.N, o.PerFile)
	extra := arg.files(lanes)
	for f := 0; f < files; f++ {
		name := dartUnitFile(f)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		for _, x := range extra {
			w.Line(fmt.Sprintf("import '%s';", x.Name))
		}
		w.Line("import 'wrap.dart';")
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			for _, l := range lanes {
				p, kind := l.Prefix, WrapKind(i)
				w.Line("")
				w.Line(fmt.Sprintf("void %sh%d(%s %s) {", p, i, arg.typ(l), arg.param(kind)))
				w.Open()
				sink := arg.take(w, l, kind, i)
				w.Close()
				w.Line("}")
				build := "build0"
				if kind == WrapCut {
					build = "cbuild0"
				}
				w.Line("")
				w.Line(fmt.Sprintf("void %su%d() {", p, i))
				w.Open()
				src := arg.send(w, l, fmt.Sprintf("%s%s(%sh%d)", p, build, p, i), i)
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(name), sink.At(name)}
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	srcs = append(srcs, dartWrapFile(lanes, o.Knobs.Knob("levels"), arg), Source{"bench.dart", []byte(dartBench)}, dartRun(files, lanes, o.N))
	srcs = append(srcs, extra...)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%sh%d", l.Prefix, r.SinkID)
			r.Source = pos[fmt.Sprintf("%s-%d", l.Name, r.SrcID)].src
			r.Sink = pos[fmt.Sprintf("%s-%d", l.Name, r.SinkID)].sink
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl, Slots: arg.slots}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// dartWrapFile is wrap.dart, as goWrapFile: for each lane the handler type, the wrappers wrap0 ... wrap(L-1), drop (which passes the
// empty request on, not the one it got), and the builders build<k> and cbuild<k>, where cbuild has drop at level L/2. calls is only there
// so a wrapper does something of its own.
func dartWrapFile(lanes []Lane, levels int, arg dartWrapArg) Source {
	w := &Writer{Indent: "  "}
	for _, x := range arg.files(lanes) {
		w.Line(fmt.Sprintf("import '%s';", x.Name))
		w.Line("")
	}
	w.Line("int calls = 0;")
	for _, l := range lanes {
		p, t := l.Prefix, arg.typ(l)
		w.Line("")
		w.Line(fmt.Sprintf("typedef %sHandler = void Function(%s);", p, t))
		wrapper := func(name string, body ...string) {
			w.Line("")
			w.Line(fmt.Sprintf("%[1]sHandler %[2]s(%[1]sHandler next) {", p, name))
			w.Open()
			w.Line(fmt.Sprintf("return (%s r) {", t))
			w.Open()
			for _, b := range body {
				w.Line(b)
			}
			w.Close()
			w.Line("};")
			w.Close()
			w.Line("}")
		}
		for k := 0; k < levels; k++ {
			wrapper(fmt.Sprintf("%swrap%d", p, k), "calls++;", "next(r);")
		}
		wrapper(p+"drop", fmt.Sprintf("next(%s);", arg.empty(l)))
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
				w.Line(fmt.Sprintf("%[1]sHandler %[2]s%[3]d(%[1]sHandler h) => %[4]s(%[5]s);", p, b.name, k, level, inner))
			}
		}
	}
	return Source{"wrap.dart", w.Bytes()}
}
