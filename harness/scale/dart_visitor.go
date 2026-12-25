package scale

import "fmt"

func init() {
	RegisterShape("dart", "visitor", dartVisitor)
}

// dartVisitor renders visitor (see visitor in shapes.go for the program), as goVisitor does. For each lane (string lane S_Node,
// S_V<i>, ...), nodes.dart has the abstract classes Node and Visitor, the node classes N<k> with their accept, and the leaf. The unit
// files have visitor i as the class V<i> with its K methods. drive.dart has the driver, which builds the chain of nodes in one
// expression, and, above part functions of hookPart visitors (dartHookPhase), build, which adds the visitors to a list, and with
// -switch 1 link, which sets the next one of each.
func dartVisitor(o Options) (Program, error) {
	sh := visitor(o.Knobs)
	n, kinds, switched := o.N, o.knob("kinds"), o.knob("switch") == 1
	lanes := dartLanes(o)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}

	target, pass := "", "" // the parameter and the argument that -switch 1 adds
	if switched {
		target, pass = ", int t", ", t"
	}
	block := func(w *Writer, head string, body func()) {
		w.Line("")
		w.Line(head + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}

	nodes := &Writer{Indent: "  "}
	for _, l := range lanes {
		p, t := dartTreePrefix(l), l.Type
		accept := fmt.Sprintf("%s accept(%sVisitor v, %s x%s)", t, p, t, target)
		block(nodes, fmt.Sprintf("abstract class %sNode", p), func() { nodes.Line(accept + ";") })
		block(nodes, fmt.Sprintf("abstract class %sVisitor", p), func() {
			for k := range kinds {
				nodes.Line(fmt.Sprintf("%s visit%d(%sN%d n, %s x%s);", t, k, p, k, t, target))
			}
		})
		for k := range kinds {
			block(nodes, fmt.Sprintf("class %sN%d extends %sNode", p, k, p), func() {
				nodes.Line(fmt.Sprintf("final %sNode child;", p))
				nodes.Line(fmt.Sprintf("%sN%d(this.child);", p, k))
				nodes.Line("")
				nodes.Line("@override")
				nodes.Line(accept + " {")
				nodes.Line(fmt.Sprintf("  return v.visit%d(this, x%s);", k, pass))
				nodes.Line("}")
			})
		}
		block(nodes, fmt.Sprintf("class %sLeaf extends %sNode", p, p), func() {
			nodes.Line("@override")
			nodes.Line(accept + " {")
			nodes.Line("  return x;")
			nodes.Line("}")
		})
	}
	srcs := []Source{{"nodes.dart", nodes.Bytes()}}

	var unitPaths []string
	for f := 0; f < dartSplit(n, o.PerFile); f++ {
		name := dartUnitFile(f)
		unitPaths = append(unitPaths, name)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		w.Line("import 'nodes.dart';")
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				dartVisitorClass(w, l, n, kinds, i, switched, name, srcPos[l.Name], sinkPos[l.Name])
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	drive := &Writer{Indent: "  "}
	for _, p := range append([]string{"bench.dart", "nodes.dart"}, unitPaths...) {
		drive.Line(fmt.Sprintf("import '%s';", p))
	}
	units := dartSplit(n, hookPart)
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		f, p := l.Prefix, dartTreePrefix(l)
		phase := func(name string, body func(i int)) string {
			root, made := dartHookPhase(drive, f+name, "List<"+p+"Visitor> vs", "vs", units, func(part int) {
				for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
					body(i)
				}
			})
			funcs += made
			return root + "(vs);"
		}
		build := phase("build", func(i int) { drive.Line(fmt.Sprintf("vs.add(%sV%d());", p, i)) })
		link := ""
		if switched {
			link = phase("link", func(i int) { drive.Line(fmt.Sprintf("(vs[%d] as %sV%d).next = vs[%d];", i, p, i, visitorNext(n, i))) })
		}
		block(drive, fmt.Sprintf("void %sdrive()", f), func() {
			drive.Line(fmt.Sprintf("final vs = <%sVisitor>[];", p))
			drive.Line(build)
			if switched {
				drive.Line(link)
			}
			root := p + "Leaf()"
			for k := kinds - 1; k >= 0; k-- {
				root = fmt.Sprintf("%sN%d(%s)", p, k, root)
			}
			drive.Line(fmt.Sprintf("final root = %s;", root))
			start := fmt.Sprintf("vs[i - i %% %d]", kinds) // visitorStart
			if switched {
				drive.Line("for (final v in vs) {")
				drive.Line(fmt.Sprintf("  root.accept(v, %s, -1);", l.Lit))
				drive.Line("}")
			}
			drive.Tok("var x = ")
			srcPos[l.Name][n] = drive.Tok(l.Source + "(").At("drive.dart")
			drive.Tok(fmt.Sprintf("%d);", n))
			drive.End()
			if switched {
				drive.Line(fmt.Sprintf("for (var i = 0; i < %d; i++) {", n))
				drive.Line(fmt.Sprintf("  x = root.accept(%s, x, i);", start))
			} else {
				drive.Line("for (final v in vs) {")
				drive.Line("  x = root.accept(v, x);")
			}
			drive.Line("}")
			sinkPos[l.Name][visitorFinal(n)] = drive.Tok(l.Sink + "(").At("drive.dart")
			drive.Tok(fmt.Sprintf("%d, x);", visitorFinal(n)))
			drive.End()
		})
		funcs++ // the driver
	}

	run := dartRunPaths([]string{"drive.dart"}, lanes, sh.Sources(n), func(l Lane) []string { return []string{l.Prefix + "drive();"} })
	srcs = append(srcs, Source{"drive.dart", drive.Bytes()}, Source{"bench.dart", []byte(dartBench)}, run)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(n, l.Name) {
			switch i := r.SinkID; {
			case i == visitorFinal(n):
				r.Func = l.Prefix + "drive"
			default:
				if i > n {
					i -= visitorSpare(n, 0)
				}
				r.Func = fmt.Sprintf("%sV%d.visit%d", dartTreePrefix(l), i, visitorKind(i, kinds))
			}
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// dartVisitorClass writes visitor i of n with its methods, and records the positions of its source and of its two sinks.
func dartVisitorClass(w *Writer, l Lane, n, kinds, i int, switched bool, file string, srcPos, sinkPos map[int]string) {
	p, t := dartTreePrefix(l), l.Type
	self, target, pass := "this", "", ""
	if switched {
		self, target, pass = "next", ", int t", ", t"
	}
	w.Line("")
	w.Line(fmt.Sprintf("class %sV%d extends %sVisitor {", p, i, p))
	w.Open()
	w.Line(fmt.Sprintf("%s spare = %s;", t, l.Zero))
	if switched {
		w.Line(fmt.Sprintf("late %sVisitor next;", p))
	}
	for k := range kinds {
		w.Line("")
		w.Line("@override")
		w.Line(fmt.Sprintf("%s visit%d(%sN%d n, %s x%s) {", t, k, p, k, t, target))
		w.Open()
		child := fmt.Sprintf("n.child.accept(%s, x%s)", self, pass)
		if k != visitorKind(i, kinds) {
			w.Line("return " + child + ";")
		} else {
			w.Line("final r = " + child + ";")
			if switched {
				w.Line(fmt.Sprintf("if (t != %d) {", i))
				w.Line("  return r;")
				w.Line("}")
			}
			for _, s := range []struct {
				id    int
				value string
			}{{i, "r"}, {visitorSpare(n, i), "spare"}} {
				sinkPos[s.id] = w.Tok(l.Sink + "(").At(file)
				w.Tok(fmt.Sprintf("%d, %s);", s.id, s.value))
				w.End()
			}
			w.Tok("return ")
			if !visitorDead(i) {
				w.Tok("r + ")
			}
			srcPos[i] = w.Tok(l.Source + "(").At(file)
			w.Tok(fmt.Sprintf("%d);", i))
			w.End()
		}
		w.Close()
		w.Line("}")
	}
	w.Close()
	w.Line("}")
}
