package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("go", "cursors", goCursors)
}

// goCursorImpl is one implementation of the cursor (see cursors in shapes.go): the fields of its type, the bodies of Next and Value,
// and the composite literal the driver builds it with. In all texts $T is the element type, $N the node type of the linked one,
// $1 the source call and $2 the literal. The fields of a body and the constructor give the element order: $1, then $2.
type goCursorImpl struct {
	fields      [][2]string // name, type
	next, value string
	build       string
}

var goCursorImpls = [9]goCursorImpl{
	{ // an array and an index
		fields: [][2]string{{"data", "[]$T"}, {"pos", "int"}},
		next:   "c.pos++\nreturn c.pos < len(c.data)",
		value:  "return c.data[c.pos]",
		build:  "{data: []$T{$1, $2}, pos: -1}",
	},
	{ // linked nodes
		fields: [][2]string{{"cur", "*$N"}, {"rest", "*$N"}},
		next:   "c.cur = c.rest\nif c.cur == nil {\n\treturn false\n}\nc.rest = c.cur.next\nreturn true",
		value:  "return c.cur.val",
		build:  "{rest: &$N{val: $1, next: &$N{val: $2}}}",
	},
	{ // two fields and a state number
		fields: [][2]string{{"first", "$T"}, {"second", "$T"}, {"state", "int"}},
		next:   "c.state++\nreturn c.state <= 2",
		value:  "if c.state == 1 {\n\treturn c.first\n}\nreturn c.second",
		build:  "{first: $1, second: $2}",
	},
	{ // a ring buffer with a head offset
		fields: [][2]string{{"ring", "[]$T"}, {"head", "int"}, {"step", "int"}},
		next:   "c.step++\nreturn c.step <= len(c.ring)",
		value:  "return c.ring[(c.head+c.step-1)%len(c.ring)]",
		build:  "{ring: []$T{$2, $1}, head: 1}",
	},
	{ // a reversed array read from the end
		fields: [][2]string{{"rev", "[]$T"}, {"pos", "int"}},
		next:   "if c.pos == 0 {\n\treturn false\n}\nc.pos--\nreturn true",
		value:  "return c.rev[c.pos]",
		build:  "{rev: []$T{$2, $1}, pos: 2}",
	},
	{ // a front and a back stack with a refill
		fields: [][2]string{{"front", "[]$T"}, {"back", "[]$T"}, {"cur", "$T"}},
		next: "if len(c.front) == 0 {\n\tfor len(c.back) > 0 {\n\t\tlast := len(c.back) - 1\n\t\tc.front = append(c.front, c.back[last])\n" +
			"\t\tc.back = c.back[:last]\n\t}\n}\nif len(c.front) == 0 {\n\treturn false\n}\nlast := len(c.front) - 1\nc.cur = c.front[last]\n" +
			"c.front = c.front[:last]\nreturn true",
		value: "return c.cur",
		build: "{back: []$T{$1, $2}}",
	},
	{ // two arrays for the even and the odd positions
		fields: [][2]string{{"even", "[]$T"}, {"odd", "[]$T"}, {"pos", "int"}},
		next:   "c.pos++\nreturn c.pos < len(c.even)+len(c.odd)",
		value:  "if c.pos%2 == 0 {\n\treturn c.even[c.pos/2]\n}\nreturn c.odd[c.pos/2]",
		build:  "{even: []$T{$1}, odd: []$T{$2}, pos: -1}",
	},
	{ // a data array behind an index table
		fields: [][2]string{{"data", "[]$T"}, {"order", "[]int"}, {"pos", "int"}},
		next:   "c.pos++\nreturn c.pos < len(c.order)",
		value:  "return c.data[c.order[c.pos]]",
		build:  "{data: []$T{$2, $1}, order: []int{1, 0}, pos: -1}",
	},
	{ // an array of chunks
		fields: [][2]string{{"chunks", "[][]$T"}, {"chunk", "int"}, {"off", "int"}},
		next: "c.off++\nfor c.chunk < len(c.chunks) && c.off >= len(c.chunks[c.chunk]) {\n\tc.chunk++\n\tc.off = 0\n}\n" +
			"return c.chunk < len(c.chunks)",
		value: "return c.chunks[c.chunk][c.off]",
		build: "{chunks: [][]$T{{$1}, {$2}}, off: -1}",
	},
}

// goCursors renders cursors (see cursors in shapes.go for the program). For each lane (string lane s_Cursor, s_C<k>, ...),
// cursors.go has the interface, the node type and the implementations. The unit files have the places use<i>. drive.go has the
// driver and, under it, part functions of hookPart places each (goHookPhase), which build the cursors and call the places.
func goCursors(o Options) (Program, error) {
	sh := cursors(o.Knobs)
	n, impls := o.N, o.knob("impls")
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}
	subst := func(l Lane, s string) string {
		return strings.NewReplacer("$T", l.Type, "$N", l.Prefix+"Node1", "$2", l.Lit).Replace(s)
	}

	types := &Writer{Indent: "\t"}
	types.Line("package main")
	for _, l := range lanes {
		p, t := l.Prefix, l.Type
		types.Line("")
		types.Line(fmt.Sprintf("type %sCursor interface {", p))
		types.Line("\tNext() bool")
		types.Line("\tValue() " + t)
		types.Line("}")
		goCursorStruct(types, p+"Node1", [][2]string{{"val", t}, {"next", "*" + p + "Node1"}})
		for k, im := range goCursorImpls[:impls] {
			typ := fmt.Sprintf("%sC%d", p, k)
			var fields [][2]string
			for _, f := range im.fields {
				fields = append(fields, [2]string{f[0], subst(l, f[1])})
			}
			goCursorStruct(types, typ, fields)
			for _, m := range [][2]string{{"Next() bool", im.next}, {"Value() " + t, im.value}} {
				types.Line("")
				types.Line(fmt.Sprintf("func (c *%s) %s {", typ, m[0]))
				types.Open()
				for _, line := range strings.Split(subst(l, m[1]), "\n") {
					types.Line(line)
				}
				types.Close()
				types.Line("}")
			}
		}
	}
	srcs := []Source{{"cursors.go", types.Bytes()}}

	for f := 0; f < goFiles(n, o.PerFile); f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i < n && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				sinkPos[l.Name][i] = goCursorUse(w, l, i, name)
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	drive := &Writer{Indent: "\t"}
	drive.Line("package main")
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		root, made := goHookPhase(drive, p+"drivePart", "", "", goFiles(n, hookPart), func(part int) {
			for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
				k := cursorsImpl(i, impls)
				before, after, _ := strings.Cut(subst(l, goCursorImpls[k].build), "$1")
				drive.Tok(fmt.Sprintf("%suse%d(&%sC%d%s", p, i, p, k, before))
				srcPos[l.Name][i] = drive.Tok(l.Source + "(").At("drive.go")
				drive.Tok(fmt.Sprintf("%d)%s)", i, after))
				drive.End()
			}
		})
		drive.Line("")
		drive.Line(fmt.Sprintf("func %sdrive() {", p))
		drive.Line("\t" + root + "()")
		drive.Line("}")
		funcs += made + 1
	}

	run := goRun(lanes, sh.Sources(n), nil, func(l Lane) []string { return []string{l.Prefix + "drive()"} })
	srcs = append(srcs, Source{"drive.go", drive.Bytes()}, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = fmt.Sprintf("%suse%d", l.Prefix, r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// goCursorStruct writes a struct type, its field types aligned as gofmt aligns them.
func goCursorStruct(w *Writer, name string, fields [][2]string) {
	width := 0
	for _, f := range fields {
		width = max(width, len(f[0]))
	}
	w.Line("")
	w.Line(fmt.Sprintf("type %s struct {", name))
	w.Open()
	for _, f := range fields {
		w.Line(fmt.Sprintf("%-*s %s", width, f[0], f[1]))
	}
	w.Close()
	w.Line("}")
}

// goCursorUse writes the place use<i> and returns the position of its sink.
func goCursorUse(w *Writer, l Lane, i int, file string) (sink string) {
	w.Line("")
	w.Line(fmt.Sprintf("func %suse%d(c %sCursor) {", l.Prefix, i, l.Prefix))
	w.Open()
	value := "c.Value()"
	switch cursorsCase(i) {
	case 0:
		w.Line("c.Next()")
	case 1:
		w.Line("c.Next()")
		w.Line("c.Next()")
	default:
		value = "acc"
		w.Line("acc := " + l.Zero)
		w.Line("for c.Next() {")
		w.Line("\tacc += c.Value()")
		w.Line("}")
	}
	sink = w.Tok(l.Sink + "(").At(file)
	w.Tok(fmt.Sprintf("%d, %s)", i, value))
	w.End()
	w.Close()
	w.Line("}")
	return sink
}
