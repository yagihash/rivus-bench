package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("dart", "cursors", dartCursors)
}

// dartCursorImpl is one implementation of the cursor (see cursors in shapes.go): the parameters of its constructor, its other
// members, the bodies of moveNext and current, and the expression the driver builds it with. In all texts $T is the element type,
// $N the node type of the linked one, $Z the zero value, $1 the source call, $2 the literal and $C the class. The elements of the
// constructor arguments give their order: $1, then $2.
type dartCursorImpl struct {
	params  [][2]string // type, name: the final fields the constructor sets
	members []string    // the other fields
	next    string
	current string
	build   string
}

var dartCursorImpls = [9]dartCursorImpl{
	{ // an array and an index
		params:  [][2]string{{"List<$T>", "data"}},
		members: []string{"int pos = -1;"},
		next:    "pos++;\nreturn pos < data.length;",
		current: "return data[pos];",
		build:   "$C([$1, $2])",
	},
	{ // linked nodes
		params:  [][2]string{{"$N", "head"}},
		members: []string{"late $N cur;", "late $N? rest = head;"},
		next:    "final r = rest;\nif (r == null) {\n  return false;\n}\ncur = r;\nrest = r.next;\nreturn true;",
		current: "return cur.val;",
		build:   "$C($N($1, $N($2)))",
	},
	{ // two fields and a state number
		params:  [][2]string{{"$T", "first"}, {"$T", "second"}},
		members: []string{"int state = 0;"},
		next:    "state++;\nreturn state <= 2;",
		current: "if (state == 1) {\n  return first;\n}\nreturn second;",
		build:   "$C($1, $2)",
	},
	{ // a ring buffer with a head offset
		params:  [][2]string{{"List<$T>", "ring"}, {"int", "head"}},
		members: []string{"int step = 0;"},
		next:    "step++;\nreturn step <= ring.length;",
		current: "return ring[(head + step - 1) % ring.length];",
		build:   "$C([$2, $1], 1)",
	},
	{ // a reversed array read from the end
		params:  [][2]string{{"List<$T>", "rev"}},
		members: []string{"late int pos = rev.length;"},
		next:    "if (pos == 0) {\n  return false;\n}\npos--;\nreturn true;",
		current: "return rev[pos];",
		build:   "$C([$2, $1])",
	},
	{ // a front and a back stack with a refill
		params:  [][2]string{{"List<$T>", "back"}},
		members: []string{"final List<$T> front = [];", "$T cur = $Z;"},
		next: "if (front.isEmpty) {\n  while (back.isNotEmpty) {\n    front.add(back.removeLast());\n  }\n}\n" +
			"if (front.isEmpty) {\n  return false;\n}\ncur = front.removeLast();\nreturn true;",
		current: "return cur;",
		build:   "$C([$1, $2])",
	},
	{ // two arrays for the even and the odd positions
		params:  [][2]string{{"List<$T>", "even"}, {"List<$T>", "odd"}},
		members: []string{"int pos = -1;"},
		next:    "pos++;\nreturn pos < even.length + odd.length;",
		current: "if (pos % 2 == 0) {\n  return even[pos ~/ 2];\n}\nreturn odd[pos ~/ 2];",
		build:   "$C([$1], [$2])",
	},
	{ // a data array behind an index table
		params:  [][2]string{{"List<$T>", "data"}, {"List<int>", "order"}},
		members: []string{"int pos = -1;"},
		next:    "pos++;\nreturn pos < order.length;",
		current: "return data[order[pos]];",
		build:   "$C([$2, $1], [1, 0])",
	},
	{ // an array of chunks
		params:  [][2]string{{"List<List<$T>>", "chunks"}},
		members: []string{"int chunk = 0;", "int off = -1;"},
		next: "off++;\nwhile (chunk < chunks.length && off >= chunks[chunk].length) {\n  chunk++;\n  off = 0;\n}\n" +
			"return chunk < chunks.length;",
		current: "return chunks[chunk][off];",
		build:   "$C([[$1], [$2]])",
	},
}

// dartCursors renders cursors (see cursors in shapes.go for the program), as goCursors does. The interface is Iterator<T> of
// dart:core, with moveNext and current, so the program declares no interface of its own. cursors.dart has, for each lane (string lane
// s_C<k>, ...), the node class and the implementations. The unit files have the places use<i>. drive.dart has the driver and, under
// it, part functions of hookPart places each (dartHookPhase), which build the cursors and call the places.
func dartCursors(o Options) (Program, error) {
	sh := cursors(o.Knobs)
	n, impls := o.N, o.knob("impls")
	lanes := dartLanes(o)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}
	subst := func(l Lane, k int, s string) string {
		return strings.NewReplacer("$T", l.Type, "$N", l.Prefix+"Node1", "$Z", l.Zero, "$2", l.Lit,
			"$C", fmt.Sprintf("%sC%d", l.Prefix, k)).Replace(s)
	}

	types := &Writer{Indent: "  "}
	for li, l := range lanes {
		p, t := l.Prefix, l.Type
		if li > 0 {
			types.Line("")
		}
		types.Line(fmt.Sprintf("class %sNode1 {", p))
		types.Open()
		types.Line(fmt.Sprintf("%sNode1(this.val, [this.next]);", p))
		types.Line(fmt.Sprintf("final %s val;", t))
		types.Line(fmt.Sprintf("final %sNode1? next;", p))
		types.Close()
		types.Line("}")
		for k, im := range dartCursorImpls[:impls] {
			typ := fmt.Sprintf("%sC%d", p, k)
			types.Line("")
			types.Line(fmt.Sprintf("class %s implements Iterator<%s> {", typ, t))
			types.Open()
			var params []string
			for _, f := range im.params {
				params = append(params, "this."+f[1])
			}
			types.Line(fmt.Sprintf("%s(%s);", typ, strings.Join(params, ", ")))
			for _, f := range im.params {
				types.Line(fmt.Sprintf("final %s %s;", subst(l, k, f[0]), f[1]))
			}
			for _, m := range im.members {
				types.Line(subst(l, k, m))
			}
			for _, m := range [][2]string{{"bool moveNext()", im.next}, {t + " get current", im.current}} {
				types.Line("")
				types.Line("@override")
				types.Line(m[0] + " {")
				types.Open()
				for _, line := range strings.Split(subst(l, k, m[1]), "\n") {
					types.Line(line)
				}
				types.Close()
				types.Line("}")
			}
			types.Close()
			types.Line("}")
		}
	}
	srcs := []Source{{"cursors.dart", types.Bytes()}}

	var unitPaths []string
	for f := 0; f < dartSplit(n, o.PerFile); f++ {
		name := dartUnitFile(f)
		unitPaths = append(unitPaths, name)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				sinkPos[l.Name][i] = dartCursorUse(w, l, i, name)
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	drive := &Writer{Indent: "  "}
	drive.Line("import 'bench.dart';")
	drive.Line("import 'cursors.dart';")
	for _, p := range unitPaths {
		drive.Line(fmt.Sprintf("import '%s';", p))
	}
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		root, made := dartHookPhase(drive, p+"drivePart", "", "", dartSplit(n, hookPart), func(part int) {
			for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
				k := cursorsImpl(i, impls)
				before, after, _ := strings.Cut(subst(l, k, dartCursorImpls[k].build), "$1")
				drive.Tok(fmt.Sprintf("%suse%d(%s", p, i, before))
				srcPos[l.Name][i] = drive.Tok(l.Source + "(").At("drive.dart")
				drive.Tok(fmt.Sprintf("%d)%s);", i, after))
				drive.End()
			}
		})
		drive.Line("")
		drive.Line(fmt.Sprintf("void %sdrive() {", p))
		drive.Line("  " + root + "();")
		drive.Line("}")
		funcs += made + 1
	}

	run := dartRunPaths([]string{"drive.dart"}, lanes, sh.Sources(n), func(l Lane) []string { return []string{l.Prefix + "drive();"} })
	srcs = append(srcs, Source{"drive.dart", drive.Bytes()}, Source{"bench.dart", []byte(dartBench)}, run)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = fmt.Sprintf("%suse%d", l.Prefix, r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	// the shape's table counts the interface as a type of the program; here it is dart:core's
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: (sh.Types(n) - 1) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// dartCursorUse writes the place use<i> and returns the position of its sink.
func dartCursorUse(w *Writer, l Lane, i int, file string) (sink string) {
	w.Line("")
	w.Line(fmt.Sprintf("void %suse%d(Iterator<%s> c) {", l.Prefix, i, l.Type))
	w.Open()
	value := "c.current"
	switch cursorsCase(i) {
	case 0:
		w.Line("c.moveNext();")
	case 1:
		w.Line("c.moveNext();")
		w.Line("c.moveNext();")
	default:
		value = "acc"
		w.Line("var acc = " + l.Zero + ";")
		w.Line("while (c.moveNext()) {")
		w.Line("  acc += c.current;")
		w.Line("}")
	}
	sink = w.Tok(l.Sink + "(").At(file)
	w.Tok(fmt.Sprintf("%d, %s);", i, value))
	w.End()
	w.Close()
	w.Line("}")
	return sink
}
