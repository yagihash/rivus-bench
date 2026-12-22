package scale

import "fmt"

func init() {
	RegisterShape("dart", "recvswap", dartRecvswap)
}

// dartRecvswap renders recvswap. tree.dart has, for each lane, the class Node, its method put, and build, which makes the spine of D+W
// nodes (each with the next node and a side leaf that nothing walks). Dart cannot assign `this`, so where Go and Rust rebind the
// receiver, put moves a local that starts as `this` to kids[0] and writes through it. Driver d<f> holds the calls k of file f:
// spine[k mod D].put(a, b, W). readout.dart has the straight-line sinks of the D+W spine nodes, which reach each node by moving its
// parameter down, in functions of -per-file nodes: readout, then readout1 and so on, each calling the next.
func dartRecvswap(o Options) (Program, error) {
	sh := recvswap(o.Knobs)
	lanes := dartLanes(o)
	d := o.knob("depth")
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}
	files := dartSplit(o.N, o.PerFile)
	paths := []string{"tree.dart"}
	var srcs []Source
	for f := 0; f < files; f++ {
		name := dartUnitFile(f)
		paths = append(paths, name)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		w.Line("import 'tree.dart';")
		for _, l := range lanes {
			w.Line("")
			w.Line(fmt.Sprintf("void %sd%d(List<%s> spine) {", l.Prefix, f, dartRecvType(l)))
			w.Open()
			for k := f * o.PerFile; k < o.N && k < (f+1)*o.PerFile; k++ {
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
				w.Tok(fmt.Sprintf(", %d);", RecvWindow))
				w.End()
			}
			w.Close()
			w.Line("}")
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	parts := dartSplit(d+RecvWindow, o.PerFile)
	readout := func(l Lane, part int) string {
		if part == 0 {
			return l.Prefix + "readout"
		}
		return fmt.Sprintf("%sreadout%d", l.Prefix, part)
	}
	w := &Writer{Indent: "  "}
	w.Line("import 'bench.dart';")
	w.Line("import 'tree.dart';")
	for _, l := range lanes {
		open := func(part int) {
			w.Line("")
			w.Line(fmt.Sprintf("void %s(%s n) {", readout(l, part), dartRecvType(l)))
			w.Open()
		}
		open(0)
		list := l.Prefix + "sum(n.l)"
		for j := 0; j < d+RecvWindow; j++ {
			if j > 0 {
				w.Line("n = n.kids[0];")
				if part := j / o.PerFile; part != (j-1)/o.PerFile {
					w.Line(readout(l, part) + "(n);")
					w.Close()
					w.Line("}")
					open(part)
				}
			}
			for i, v := range []string{"n.s", list, "n.kids[1].s"} {
				id := 3*j + i
				sinkPos[l.Name][id] = w.Tok(l.Sink + "(").At("readout.dart")
				w.Tok(fmt.Sprintf("%d, %s);", id, v))
				w.End()
			}
		}
		w.Close()
		w.Line("}")
	}
	paths = append(paths, "readout.dart")

	run := dartRunPaths(paths, lanes, sh.Sources(o.N), func(l Lane) []string {
		c := []string{fmt.Sprintf("final spine = %sbuild(%d);", l.Prefix, d+RecvWindow)}
		for f := 0; f < files; f++ {
			c = append(c, fmt.Sprintf("%sd%d(spine);", l.Prefix, f))
		}
		return append(c, l.Prefix+"readout(spine[0]);")
	})
	srcs = append(srcs, dartRecvTree(lanes), Source{"readout.dart", w.Bytes()}, Source{"bench.dart", []byte(dartBench)}, run)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = readout(l, r.SinkID/3/o.PerFile)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: (sh.Functions(o.N) + files + parts - 1) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

func dartRecvType(l Lane) string {
	if l.Name == "string" {
		return "NodeS"
	}
	return "Node"
}

// dartRecvTree is tree.dart. The helper sum, which reads a list for its sink, is not counted in the functions of the shape, as in Go.
func dartRecvTree(lanes []Lane) Source {
	w := &Writer{Indent: "  "}
	for i, l := range lanes {
		t, p := dartRecvType(l), l.Prefix
		if i > 0 {
			w.Line("")
		}
		w.Line(fmt.Sprintf("class %s {", t))
		w.Open()
		w.Line(fmt.Sprintf("List<%s> kids = [];", t))
		w.Line(fmt.Sprintf("%s s = %s;", l.Type, l.Zero))
		w.Line(fmt.Sprintf("List<%s> l = [];", l.Type))
		w.Line("")
		w.Line(fmt.Sprintf("void put(%s a, %s b, int steps) {", l.Type, l.Type))
		w.Open()
		w.Line("var n = this;")
		w.Line("for (var i = 0; i < steps; i++) {")
		w.Open()
		w.Line("n.s = a;")
		w.Line("n.l.add(b);")
		w.Line("if (n.kids.isEmpty) {")
		w.Line("  return;")
		w.Line("}")
		w.Line("n = n.kids[0];")
		w.Close()
		w.Line("}")
		w.Close()
		w.Line("}")
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("List<%s> %sbuild(int nodes) {", t, p))
		w.Open()
		w.Line(fmt.Sprintf("final spine = [%s()];", t))
		w.Line("for (var i = 0; i < nodes; i++) {")
		w.Open()
		w.Line(fmt.Sprintf("spine[i].kids = [%s(), %s()];", t, t))
		w.Line("spine.add(spine[i].kids[0]);")
		w.Close()
		w.Line("}")
		w.Line("return spine;")
		w.Close()
		w.Line("}")
		w.Line("")
		if l.Name == "string" {
			w.Line(fmt.Sprintf("String %ssum(List<String> l) => l.join();", p))
			continue
		}
		w.Line("int sum(List<int> l) {")
		w.Open()
		w.Line("var t = 0;")
		w.Line("for (final v in l) {")
		w.Line("  t += v;")
		w.Line("}")
		w.Line("return t;")
		w.Close()
		w.Line("}")
	}
	return Source{"tree.dart", w.Bytes()}
}
