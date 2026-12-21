package scale

import "fmt"

func init() {
	RegisterShape("go", "wrap", func(o Options) (Program, error) {
		if o.wrapWide() {
			return goWrap(o, goWrapWide(wideSize(o.Knobs)))
		}
		return goWrap(o, goWrapLane)
	})
	RegisterWrapWide("go")
}

// goWrapArg is what the request of wrap is: its type, the empty request that drop passes on, the body of unit i, which calls the chain
// around handler i with a request that holds source i, the parameter of handler i of one kind and its body, which records one sink. Both
// bodies return the position of their token. files are the files the request needs besides those of wrap, slots its slots (0 for none).
// Another request is another goWrapArg; the chain and the rows do not change.
type goWrapArg struct {
	typ, empty func(l Lane) string
	param      func(kind int) string
	files      func(lanes []Lane) []Source
	slots      int
	send       func(w *Writer, l Lane, chain string, i int) Pos
	take       func(w *Writer, l Lane, kind, i int) Pos
}

// goWrapLane is the request that is one value of the lane.
var goWrapLane = goWrapArg{
	typ:   func(l Lane) string { return l.Type },
	empty: func(l Lane) string { return l.Zero },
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
		w.Tok(fmt.Sprintf("%d))", i))
		w.End()
		return src
	},
	take: func(w *Writer, l Lane, kind, i int) Pos {
		v := "r"
		if kind == WrapConst {
			v = l.Lit
		}
		sink := w.Tok(l.Sink + "(")
		w.Tok(fmt.Sprintf("%d, %s)", i, v))
		w.End()
		return sink
	},
}

// goWrapWide is the request that is a wide value (-wrap-arg wide): unit i builds its own value and fills its K slots from source i, drop
// passes on a new empty value, and a handler of kind pass or cut sends the value through the rebuild functions and the hops and reads the
// first own slot; a const handler reads the slot after the last own one, which nothing wrote.
func goWrapWide(ws WideSize) goWrapArg {
	return goWrapArg{
		typ:   func(l Lane) string { return "*" + l.Prefix + "W0" },
		empty: func(l Lane) string { return l.Prefix + "new_wide()" },
		param: func(int) string { return "w" },
		files: func(lanes []Lane) []Source { return []Source{goWideFile(lanes, ws)} },
		slots: ws.Slots(),
		send: func(w *Writer, l Lane, chain string, i int) Pos {
			return goWideFill(w, l, ws, i, chain)
		},
		take: func(w *Writer, l Lane, kind, i int) Pos {
			slot := i % ws.Slots()
			if kind == WrapConst {
				slot = (slot + ws.Filled) % ws.Slots()
			} else {
				goWidePass(w, l, ws)
			}
			sink := w.Tok(l.Sink + "(")
			w.Tok(fmt.Sprintf("%d, %sget_%d(w))", i, l.Prefix, slot))
			w.End()
			return sink
		},
	}
}

// goWrap renders wrap: unit i is u<i>, which calls build0 (cbuild0 for a cut handler) around the handler h<i> with the request. The
// wrappers and builders are in wrap.go (goWrapFile, written once for both lanes); the handlers and units are in the unit files.
func goWrap(o Options, arg goWrapArg) (Program, error) {
	sh := wrapOf(o)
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
				p, kind := l.Prefix, WrapKind(i)
				w.Line("")
				w.Line(fmt.Sprintf("func %sh%d(%s %s) {", p, i, arg.param(kind), arg.typ(l)))
				w.Open()
				sink := arg.take(w, l, kind, i)
				w.Close()
				w.Line("}")
				build := "build0"
				if kind == WrapCut {
					build = "cbuild0"
				}
				w.Line("")
				w.Line(fmt.Sprintf("func %su%d() {", p, i))
				w.Open()
				src := arg.send(w, l, fmt.Sprintf("%s%s(%sh%d)", p, build, p, i), i)
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(name), sink.At(name)}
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
	srcs = append(srcs, goWrapFile(lanes, o.Knobs.Knob("levels"), arg), Source{"bench.go", []byte(goBench)}, run, mod)
	srcs = append(srcs, arg.files(lanes)...)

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

// goWrapFile is wrap.go: for each lane the handler type, the wrappers wrap0 ... wrap(L-1), drop (which passes the empty request on, not
// the one it got), and the builders build<k> and cbuild<k>: build<k> puts wrap<k> around build<k+1>, and cbuild is the same with drop at
// level L/2. One function per level keeps the code O(L) with no long expression. calls is only there so a wrapper does something of its own.
func goWrapFile(lanes []Lane, levels int, arg goWrapArg) Source {
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	w.Line("")
	w.Line("var calls int")
	fun := func(head string, body ...string) {
		w.Line("")
		w.Line("func " + head + " {")
		w.Open()
		for _, b := range body {
			w.Line(b)
		}
		w.Close()
		w.Line("}")
	}
	for _, l := range lanes {
		p, t := l.Prefix, arg.typ(l)
		w.Line("")
		w.Line(fmt.Sprintf("type %shandler func(%s)", p, t))
		sig := fmt.Sprintf("(next %shandler) %shandler", p, p)
		wrapper := func(name string, body ...string) {
			lines := []string{fmt.Sprintf("return func(r %s) {", t)}
			for _, b := range body {
				lines = append(lines, "\t"+b)
			}
			fun(name+sig, append(lines, "}")...)
		}
		for k := 0; k < levels; k++ {
			wrapper(fmt.Sprintf("%swrap%d", p, k), "calls++", "next(r)")
		}
		fun(p+"drop"+sig, fmt.Sprintf("return func(%s) { next(%s) }", t, arg.empty(l)))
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
				fun(fmt.Sprintf("%s%d(h %shandler) %shandler", b.name, k, p, p), fmt.Sprintf("return %s(%s)", level, inner))
			}
		}
	}
	return Source{"wrap.go", w.Bytes()}
}
