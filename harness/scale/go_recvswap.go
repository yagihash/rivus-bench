package scale

import "fmt"

func init() {
	RegisterShape("go", "recvswap", goRecvswap)
}

// goRecvswap renders recvswap. tree.go has, for each lane, the type Node, the method put, which rebinds its receiver to kids[0], and
// build, which makes the spine of D+W nodes (each with the next node and a side leaf that nothing walks). Driver d<f> holds the calls
// k of file f: spine[k mod D].put(a, b, W). readout.go has the straight-line sinks of the D+W spine nodes, which reach each node by the
// same rebinding, in functions of -per-file nodes: readout, then readout1 and so on, each calling the next.
func goRecvswap(o Options) (Program, error) {
	sh := recvswap(o.Knobs)
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	d := o.knob("depth")
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}
	files := goFiles(o.N, o.PerFile)
	var srcs []Source
	for f := 0; f < files; f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for _, l := range lanes {
			w.Line("")
			w.Line(fmt.Sprintf("func %sd%d(spine []*%s) {", l.Prefix, f, goRecvType(l)))
			w.Open()
			for k := f * o.PerFile; k < o.N && goFileOf(k, o.PerFile) == f; k++ {
				arg := func(tainted bool, id int) {
					if !tainted {
						w.Tok(l.Lit)
						return
					}
					srcPos[l.Name][id] = w.Tok(l.Source + "(").At(name)
					w.Tok(fmt.Sprintf("%d)", id))
				}
				w.Tok(fmt.Sprintf("spine[%d].put(", k%d))
				arg(k%2 == 0, recvASource(k))
				w.Tok(", ")
				arg(k%3 == 0, recvBSource(o.N, k))
				w.Tok(fmt.Sprintf(", %d)", RecvWindow))
				w.End()
			}
			w.Close()
			w.Line("}")
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	parts := goFiles(d+RecvWindow, o.PerFile)
	readout := func(l Lane, part int) string {
		if part == 0 {
			return l.Prefix + "readout"
		}
		return fmt.Sprintf("%sreadout%d", l.Prefix, part)
	}
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	for _, l := range lanes {
		open := func(part int) {
			w.Line("")
			w.Line(fmt.Sprintf("func %s(n *%s) {", readout(l, part), goRecvType(l)))
			w.Open()
		}
		open(0)
		list := l.Prefix + "sum(n.l)"
		for j := 0; j < d+RecvWindow; j++ {
			if j > 0 {
				w.Line("n = n.kids[0]")
				if part := goFileOf(j, o.PerFile); part != goFileOf(j-1, o.PerFile) {
					w.Line(readout(l, part) + "(n)")
					w.Close()
					w.Line("}")
					open(part)
				}
			}
			for i, v := range []string{"n.s", list, "n.kids[1].s"} {
				id := 3*j + i
				sinkPos[l.Name][id] = w.Tok(l.Sink + "(").At("readout.go")
				w.Tok(fmt.Sprintf("%d, %s)", id, v))
				w.End()
			}
		}
		w.Close()
		w.Line("}")
	}

	run := goRun(lanes, sh.Sources(o.N), nil, func(l Lane) []string {
		c := []string{fmt.Sprintf("spine := %sbuild(%d)", l.Prefix, d+RecvWindow)}
		for f := 0; f < files; f++ {
			c = append(c, fmt.Sprintf("%sd%d(spine)", l.Prefix, f))
		}
		return append(c, l.Prefix+"readout(spine[0])")
	})
	srcs = append(srcs, goRecvTree(lanes), Source{"readout.go", w.Bytes()}, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = readout(l, goFileOf(r.SinkID/3, o.PerFile))
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: (sh.Functions(o.N) + files + parts - 1) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

func goRecvType(l Lane) string {
	if l.Name == "string" {
		return "NodeS"
	}
	return "Node"
}

// goRecvTree is tree.go. The helper sum, which reads a list for its sink, stands for the sum or join of the other languages' standard
// library and is not counted in the functions of the shape.
func goRecvTree(lanes []Lane) Source {
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	for _, l := range lanes {
		if l.Name == "string" {
			w.Line("")
			w.Line(`import "strings"`)
		}
	}
	for _, l := range lanes {
		t, p := goRecvType(l), l.Prefix
		w.Line("")
		w.Line(fmt.Sprintf("type %s struct {", t))
		w.Open()
		w.Line("kids []*" + t)
		w.Line("s    " + l.Type)
		w.Line("l    []" + l.Type)
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("func (n *%s) put(a, b %s, steps int) {", t, l.Type))
		w.Open()
		w.Line("for i := 0; i < steps; i++ {")
		w.Open()
		w.Line("n.s = a")
		w.Line("n.l = append(n.l, b)")
		w.Line("if len(n.kids) == 0 {")
		w.Line("\treturn")
		w.Line("}")
		w.Line("n = n.kids[0]")
		w.Close()
		w.Line("}")
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("func %sbuild(nodes int) []*%s {", p, t))
		w.Open()
		w.Line(fmt.Sprintf("spine := []*%s{{}}", t))
		w.Line("for i := 0; i < nodes; i++ {")
		w.Open()
		w.Line(fmt.Sprintf("spine[i].kids = []*%s{{}, {}}", t))
		w.Line("spine = append(spine, spine[i].kids[0])")
		w.Close()
		w.Line("}")
		w.Line("return spine")
		w.Close()
		w.Line("}")
		w.Line("")
		if l.Name == "string" {
			w.Line(fmt.Sprintf(`func %ssum(l []string) string { return strings.Join(l, "") }`, p))
			continue
		}
		w.Line("func sum(l []int) (t int) {")
		w.Open()
		w.Line("for _, v := range l {")
		w.Line("\tt += v")
		w.Line("}")
		w.Line("return t")
		w.Close()
		w.Line("}")
	}
	return Source{"tree.go", w.Bytes()}
}
