package scale

import "fmt"

func init() {
	RegisterShape("go", "visitor", goVisitor)
}

// goVisitor renders visitor (see visitor in shapes.go for the program). For each lane (string lane s_Node, s_V<i>, ...), nodes.go has
// the interfaces Node and Visitor, the node types N<k> with their Accept and their constructors new<k>, each building the rest of
// the chain, and the leaf. The unit files have visitor i as the type V<i> with its K methods. drive.go has the driver and, above
// part functions of hookPart visitors (goHookPhase), build, which makes the visitors, and with -switch 1 link, which sets the next
// one of each.
func goVisitor(o Options) (Program, error) {
	sh := visitor(o.Knobs)
	n, kinds, switched := o.N, o.knob("kinds"), o.knob("switch") == 1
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

	target, pass := "", "" // the parameter and the argument that -switch 1 adds
	if switched {
		target, pass = ", t int", ", t"
	}
	block := func(w *Writer, head string, body func()) {
		w.Line("")
		w.Line(head + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}

	nodes := &Writer{Indent: "\t"}
	nodes.Line("package main")
	for _, l := range lanes {
		p, t := l.Prefix, l.Type
		accept := fmt.Sprintf("Accept(v %sVisitor, x %s%s) %s", p, t, target, t)
		block(nodes, fmt.Sprintf("type %sNode interface", p), func() { nodes.Line(accept) })
		block(nodes, fmt.Sprintf("type %sVisitor interface", p), func() {
			for k := range kinds {
				nodes.Line(fmt.Sprintf("Visit%d(n *%sN%d, x %s%s) %s", k, p, k, t, target, t))
			}
		})
		for k := range kinds {
			block(nodes, fmt.Sprintf("type %sN%d struct", p, k), func() { nodes.Line(fmt.Sprintf("child %sNode", p)) })
			block(nodes, fmt.Sprintf("func (n *%sN%d) %s", p, k, accept), func() {
				nodes.Line(fmt.Sprintf("return v.Visit%d(n, x%s)", k, pass))
			})
			block(nodes, fmt.Sprintf("func %snew%d() %sNode", p, k, p), func() {
				child := fmt.Sprintf("%snew%d()", p, k+1)
				if k == kinds-1 {
					child = "&" + p + "Leaf{}"
				}
				nodes.Line(fmt.Sprintf("return &%sN%d{child: %s}", p, k, child))
			})
		}
		nodes.Line("")
		nodes.Line(fmt.Sprintf("type %sLeaf struct{}", p))
		block(nodes, fmt.Sprintf("func (n *%sLeaf) %s", p, accept), func() { nodes.Line("return x") })
	}
	srcs := []Source{{"nodes.go", nodes.Bytes()}}

	for f := 0; f < goFiles(n, o.PerFile); f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i < n && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				goVisitorType(w, l, n, kinds, i, switched, name, srcPos[l.Name], sinkPos[l.Name])
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	drive := &Writer{Indent: "\t"}
	drive.Line("package main")
	units := goFiles(n, hookPart)
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		phase := func(name string, body func(i int)) {
			root, made := goHookPhase(drive, p+name, "vs []"+p+"Visitor", "vs", units, func(part int) {
				for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
					body(i)
				}
			})
			funcs += made
			drive.Line("")
			drive.Line(fmt.Sprintf("func %s%sAll(vs []%sVisitor) {", p, name, p))
			drive.Line("\t" + root + "(vs)")
			drive.Line("}")
			funcs++
		}
		phase("build", func(i int) { drive.Line(fmt.Sprintf("vs[%d] = &%sV%d{}", i, p, i)) })
		if switched {
			phase("link", func(i int) { drive.Line(fmt.Sprintf("vs[%d].(*%sV%d).next = vs[%d]", i, p, i, visitorNext(n, i))) })
		}
		block(drive, fmt.Sprintf("func %sdrive()", p), func() {
			drive.Line(fmt.Sprintf("vs := make([]%sVisitor, %d)", p, n))
			drive.Line(p + "buildAll(vs)")
			if switched {
				drive.Line(p + "linkAll(vs)")
			}
			drive.Line(fmt.Sprintf("root := %snew0()", p))
			start := fmt.Sprintf("vs[i-i%%%d]", kinds) // visitorStart
			if switched {
				drive.Line(fmt.Sprintf("for i := range %d {", n))
				drive.Line(fmt.Sprintf("\troot.Accept(%s, %s, -1)", start, l.Lit))
				drive.Line("}")
			}
			drive.Tok("x := ")
			srcPos[l.Name][n] = drive.Tok(l.Source + "(").At("drive.go")
			drive.Tok(fmt.Sprintf("%d)", n))
			drive.End()
			if switched {
				drive.Line(fmt.Sprintf("for i := range %d {", n))
				drive.Line(fmt.Sprintf("\tx = root.Accept(%s, x, i)", start))
			} else {
				drive.Line("for _, v := range vs {")
				drive.Line("\tx = root.Accept(v, x)")
			}
			drive.Line("}")
			sinkPos[l.Name][visitorFinal(n)] = drive.Tok(l.Sink + "(").At("drive.go")
			drive.Tok(fmt.Sprintf("%d, x)", visitorFinal(n)))
			drive.End()
		})
		funcs += kinds + 1 // the constructors and the driver
	}

	run := goRun(lanes, sh.Sources(n), nil, func(l Lane) []string { return []string{l.Prefix + "drive()"} })
	srcs = append(srcs, Source{"drive.go", drive.Bytes()}, Source{"bench.go", []byte(goBench)}, run, mod)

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
				r.Func = fmt.Sprintf("%sV%d.Visit%d", l.Prefix, i, visitorKind(i, kinds))
			}
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// goVisitorType writes visitor i of n with its methods, and records the positions of its source and of its two sinks.
func goVisitorType(w *Writer, l Lane, n, kinds, i int, switched bool, file string, srcPos, sinkPos map[int]string) {
	p, t := l.Prefix, l.Type
	typ := fmt.Sprintf("%sV%d", p, i)
	self, target, pass := "v", "", ""
	if switched {
		self, target, pass = "v.next", ", t int", ", t"
	}
	w.Line("")
	w.Line(fmt.Sprintf("type %s struct {", typ))
	w.Open()
	w.Line("spare " + t)
	if switched {
		w.Line(fmt.Sprintf("next  %sVisitor", p)) // padded as gofmt aligns it
	}
	w.Close()
	w.Line("}")
	for k := range kinds {
		w.Line("")
		w.Line(fmt.Sprintf("func (v *%s) Visit%d(n *%sN%d, x %s%s) %s {", typ, k, p, k, t, target, t))
		w.Open()
		child := fmt.Sprintf("n.child.Accept(%s, x%s)", self, pass)
		if k != visitorKind(i, kinds) {
			w.Line("return " + child)
		} else {
			w.Line("r := " + child)
			if switched {
				w.Line(fmt.Sprintf("if t != %d {", i))
				w.Line("\treturn r")
				w.Line("}")
			}
			for _, s := range []struct {
				id    int
				value string
			}{{i, "r"}, {visitorSpare(n, i), "v.spare"}} {
				sinkPos[s.id] = w.Tok(l.Sink + "(").At(file)
				w.Tok(fmt.Sprintf("%d, %s)", s.id, s.value))
				w.End()
			}
			w.Tok("return ")
			if !visitorDead(i) {
				w.Tok("r + ")
			}
			srcPos[i] = w.Tok(l.Source + "(").At(file)
			w.Tok(fmt.Sprintf("%d)", i))
			w.End()
		}
		w.Close()
		w.Line("}")
	}
}
