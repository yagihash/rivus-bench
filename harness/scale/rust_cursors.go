package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("rust", "cursors", rustCursors)
}

// rustCursorImpl is one implementation of the cursor (see cursors in shapes.go): the fields of its struct, the bodies of advance
// and current, and the fields of the struct expression the driver builds it with. In all texts $T is the element type, $N the node
// type of the linked one, $Z the zero value, $K what copies an element out of its storage, $1 the source call and $2 the literal.
// The fields of a body and the constructor give the element order: $1, then $2. A position counts the elements advanced over, so
// that it is never negative.
type rustCursorImpl struct {
	fields        [][2]string // name, type
	advance, read string
	build         string
}

var rustCursorImpls = [9]rustCursorImpl{
	{ // an array and an index
		fields:  [][2]string{{"data", "Vec<$T>"}, {"pos", "usize"}},
		advance: "self.pos += 1;\nself.pos <= self.data.len()",
		read:    "self.data[self.pos - 1]$K",
		build:   "data: vec![$1, $2], pos: 0",
	},
	{ // linked nodes
		fields: [][2]string{{"cur", "Option<Box<$N>>"}, {"rest", "Option<Box<$N>>"}},
		advance: "let Some(mut node) = self.rest.take() else {\n    return false;\n};\nself.rest = node.next.take();\n" +
			"self.cur = Some(node);\ntrue",
		read:  "self.cur.as_ref().unwrap().val$K",
		build: "cur: None, rest: Some(Box::new($N { val: $1, next: Some(Box::new($N { val: $2, next: None })) }))",
	},
	{ // two fields and a state number
		fields:  [][2]string{{"first", "$T"}, {"second", "$T"}, {"state", "usize"}},
		advance: "self.state += 1;\nself.state <= 2",
		read:    "if self.state == 1 {\n    return self.first$K;\n}\nself.second$K",
		build:   "first: $1, second: $2, state: 0",
	},
	{ // a ring buffer with a head offset
		fields:  [][2]string{{"ring", "Vec<$T>"}, {"head", "usize"}, {"step", "usize"}},
		advance: "self.step += 1;\nself.step <= self.ring.len()",
		read:    "self.ring[(self.head + self.step - 1) % self.ring.len()]$K",
		build:   "ring: vec![$2, $1], head: 1, step: 0",
	},
	{ // a reversed array read from the end
		fields:  [][2]string{{"rev", "Vec<$T>"}, {"pos", "usize"}},
		advance: "if self.pos == 0 {\n    return false;\n}\nself.pos -= 1;\ntrue",
		read:    "self.rev[self.pos]$K",
		build:   "rev: vec![$2, $1], pos: 2",
	},
	{ // a front and a back stack with a refill
		fields: [][2]string{{"front", "Vec<$T>"}, {"back", "Vec<$T>"}, {"cur", "$T"}},
		advance: "if self.front.is_empty() {\n    while let Some(v) = self.back.pop() {\n        self.front.push(v);\n    }\n}\n" +
			"let Some(v) = self.front.pop() else {\n    return false;\n};\nself.cur = v;\ntrue",
		read:  "self.cur$K",
		build: "front: Vec::new(), back: vec![$1, $2], cur: $Z",
	},
	{ // two arrays for the even and the odd positions
		fields:  [][2]string{{"even", "Vec<$T>"}, {"odd", "Vec<$T>"}, {"pos", "usize"}},
		advance: "self.pos += 1;\nself.pos <= self.even.len() + self.odd.len()",
		read:    "let at = self.pos - 1;\nif at % 2 == 0 {\n    return self.even[at / 2]$K;\n}\nself.odd[at / 2]$K",
		build:   "even: vec![$1], odd: vec![$2], pos: 0",
	},
	{ // a data array behind an index table
		fields:  [][2]string{{"data", "Vec<$T>"}, {"order", "Vec<usize>"}, {"pos", "usize"}},
		advance: "self.pos += 1;\nself.pos <= self.order.len()",
		read:    "self.data[self.order[self.pos - 1]]$K",
		build:   "data: vec![$2, $1], order: vec![1, 0], pos: 0",
	},
	{ // an array of chunks
		fields: [][2]string{{"chunks", "Vec<Vec<$T>>"}, {"chunk", "usize"}, {"off", "usize"}},
		advance: "while self.chunk < self.chunks.len() && self.off >= self.chunks[self.chunk].len() {\n    self.chunk += 1;\n" +
			"    self.off = 0;\n}\nif self.chunk >= self.chunks.len() {\n    return false;\n}\nself.off += 1;\ntrue",
		read:  "self.chunks[self.chunk][self.off - 1]$K",
		build: "chunks: vec![vec![$1], vec![$2]], chunk: 0, off: 0",
	},
}

// rustCursors renders cursors (see cursors in shapes.go for the program), as goCursors does. The interface is a trait of the
// program's own, since std's Iterator::next both advances and reads; a place takes a &mut dyn of it. For each lane (string lane
// S_Cursor, S_C<k>, ...), cursors.rs has the trait, the node struct and the implementations. The unit files have the places use<i>.
// drive.rs has the driver and, above it, part functions of hookPart places each (rustHookPhase), which build the cursors and call
// the places.
func rustCursors(o Options) (Program, error) {
	sh := cursors(o.Knobs)
	n, impls := o.N, o.knob("impls")
	lanes := rustLanes(o)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}
	name := func(l Lane, base string) string { return strings.ToUpper(l.Prefix) + base }
	subst := func(l Lane, s string) string {
		lit, clone := l.Lit, ""
		if l.Name == "string" {
			lit, clone = l.Lit+".to_string()", ".clone()"
		}
		return strings.NewReplacer("$T", l.Type, "$N", name(l, "Node1"), "$Z", rustTostringZero(l), "$K", clone, "$2", lit).Replace(s)
	}
	block := func(w *Writer, head string, body func()) {
		w.Line("")
		w.Line(head + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}
	lines := func(w *Writer, text string) {
		for _, line := range strings.Split(text, "\n") {
			w.Line(line)
		}
	}

	types := &Writer{Indent: "    "}
	for _, l := range lanes {
		t := l.Type
		block(types, "pub trait "+name(l, "Cursor"), func() {
			types.Line("fn advance(&mut self) -> bool;")
			types.Line("fn current(&self) -> " + t + ";")
		})
		block(types, "pub struct "+name(l, "Node1"), func() {
			types.Line("pub val: " + t + ",")
			types.Line("pub next: Option<Box<" + name(l, "Node1") + ">>,")
		})
		for k, im := range rustCursorImpls[:impls] {
			typ := name(l, fmt.Sprintf("C%d", k))
			block(types, "pub struct "+typ, func() {
				for _, f := range im.fields {
					types.Line(fmt.Sprintf("pub %s: %s,", f[0], subst(l, f[1])))
				}
			})
			block(types, fmt.Sprintf("impl %s for %s", name(l, "Cursor"), typ), func() {
				types.Line("fn advance(&mut self) -> bool {")
				types.Open()
				lines(types, subst(l, im.advance))
				types.Close()
				types.Line("}")
				types.Line("")
				types.Line("fn current(&self) -> " + t + " {")
				types.Open()
				lines(types, subst(l, im.read))
				types.Close()
				types.Line("}")
			})
		}
	}
	srcs := []Source{{"cursors.rs", types.Bytes()}}

	var unitMods []string
	for f := 0; f < rustFiles(n, o.PerFile); f++ {
		file := rustFile(f)
		unitMods = append(unitMods, rustMod(f))
		w := &Writer{Indent: "    "}
		var sinks []string
		for _, l := range lanes {
			sinks = append(sinks, l.Sink)
		}
		w.Line("use crate::" + rustUseList("bench", sinks) + ";")
		w.Line("use crate::cursors::*;")
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				block(w, fmt.Sprintf("pub fn %suse%d(c: &mut dyn %s)", l.Prefix, i, name(l, "Cursor")), func() {
					sinkPos[l.Name][i] = rustCursorUse(w, l, i, file)
				})
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}

	drive := &Writer{Indent: "    "}
	var sources []string
	for _, l := range lanes {
		sources = append(sources, l.Source)
	}
	drive.Line("use crate::" + rustUseList("bench", sources) + ";")
	drive.Line("use crate::cursors::*;")
	for _, m := range unitMods {
		drive.Line("use crate::" + m + "::*;")
	}
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		root, made := rustHookPhase(drive, p+"drive_part", "", "", rustFiles(n, hookPart), func(part int) {
			for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
				k := cursorsImpl(i, impls)
				before, after, _ := strings.Cut(subst(l, rustCursorImpls[k].build), "$1")
				drive.Tok(fmt.Sprintf("%suse%d(&mut %s { %s", p, i, name(l, fmt.Sprintf("C%d", k)), before))
				srcPos[l.Name][i] = drive.Tok(l.Source + "(").At("drive.rs")
				drive.Tok(fmt.Sprintf("%d)%s });", i, after))
				drive.End()
			}
		})
		block(drive, fmt.Sprintf("pub fn %sdrive()", p), func() { drive.Line(root + "();") })
		funcs += made + 1
	}

	calls := map[string][]string{}
	counts := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		calls[l.Name] = []string{"crate::drive::" + l.Prefix + "drive()"}
		counts[l.Name] = sh.Sources(n)
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = fmt.Sprintf("%suse%d", l.Prefix, r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, Source{"drive.rs", drive.Bytes()}, rustRun(calls, counts))
	srcs = append(srcs, rustSupportMods(append([]string{"cursors", "drive"}, unitMods...))...)
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustCursorUse writes the body of the place use<i> and returns the position of its sink.
func rustCursorUse(w *Writer, l Lane, i int, file string) (sink string) {
	value := ampOf(l) + "c.current()"
	switch cursorsCase(i) {
	case 0:
		w.Line("c.advance();")
	case 1:
		w.Line("c.advance();")
		w.Line("c.advance();")
	default:
		value = ampOf(l) + "acc"
		w.Line("let mut acc = " + rustTostringZero(l) + ";")
		w.Line("while c.advance() {")
		w.Line("    acc += " + ampOf(l) + "c.current();")
		w.Line("}")
	}
	sink = w.Tok(l.Sink + "(").At(file)
	w.Tok(fmt.Sprintf("%d, %s);", i, value))
	w.End()
	return sink
}
