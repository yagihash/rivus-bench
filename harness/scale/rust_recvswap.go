package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("rust", "recvswap", rustRecvswap)
}

// rustRecvswap renders recvswap. tree.rs has, for each lane, the type Node, the method put, which rebinds its receiver to kids[0],
// and build, which returns the root of a spine of D+W nodes (each with the next node and a side leaf that nothing walks). The nodes
// own each other, so there cannot also be a list of the spine nodes: unlike Go and Dart, the drivers reach the start node of a call by
// a cursor moved along kids[0], not by an index into a list. Driver d<f> holds the calls k of file f: it walks from the root to node
// (f * per-file) mod D, then each call is n.put(a, b, W) and moves the cursor to n.kids[0], or back to the root when the next k mod D
// is 0. readout.rs has the straight-line sinks of the D+W spine nodes, which reach each node in the same way, in functions of
// -per-file nodes: readout, then readout1 and so on, each calling the next.
func rustRecvswap(o Options) (Program, error) {
	sh := recvswap(o.Knobs)
	lanes := rustLanes(o)
	d := o.knob("depth")
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	var sources, sinks, types []string
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
		sources, sinks, types = append(sources, l.Source), append(sinks, l.Sink), append(types, goRecvType(l))
	}
	use := func(mod string, names []string) string {
		return fmt.Sprintf("use crate::%s::{%s};", mod, strings.Join(names, ", "))
	}
	files := rustFiles(o.N, o.PerFile)
	var srcs []Source
	var mods []string
	for f := 0; f < files; f++ {
		name := rustFile(f)
		mods = append(mods, rustMod(f))
		w := &Writer{Indent: "    "}
		w.Line(use("bench", sources))
		w.Line(use("tree", types))
		first, end := f*o.PerFile, min(o.N, (f+1)*o.PerFile)
		for _, l := range lanes {
			w.Line("")
			w.Line(fmt.Sprintf("pub fn %sd%d(root: &mut %s) {", l.Prefix, f, goRecvType(l)))
			w.Open()
			w.Line(fmt.Sprintf("let mut n: &mut %s = &mut *root;", goRecvType(l)))
			if start := first % d; start > 0 {
				w.Line(fmt.Sprintf("for _ in 0..%d {", start))
				w.Open()
				w.Line("n = &mut n.kids[0];")
				w.Close()
				w.Line("}")
			}
			for k := first; k < end; k++ {
				arg := func(tainted bool, id int) {
					if !tainted {
						w.Tok(rustRecvLit(l))
						return
					}
					srcPos[l.Name][id] = w.Tok(l.Source + "(").At(name)
					w.Tok(fmt.Sprintf("%d)", id))
				}
				w.Tok("n.put(")
				arg(k%2 == 0, recvASource(k))
				w.Tok(", ")
				arg(k%3 == 0, recvBSource(o.N, k))
				w.Tok(fmt.Sprintf(", %d);", RecvWindow))
				w.End()
				if k+1 == end {
					continue
				}
				if (k+1)%d == 0 {
					w.Line("n = &mut *root;")
				} else {
					w.Line("n = &mut n.kids[0];")
				}
			}
			w.Close()
			w.Line("}")
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	parts := rustFiles(d+RecvWindow, o.PerFile)
	readout := func(l Lane, part int) string {
		if part == 0 {
			return l.Prefix + "readout"
		}
		return fmt.Sprintf("%sreadout%d", l.Prefix, part)
	}
	w := &Writer{Indent: "    "}
	w.Line(use("bench", sinks))
	w.Line(use("tree", types))
	for _, l := range lanes {
		open := func(part int) {
			w.Line("")
			w.Line(fmt.Sprintf("pub fn %s(mut n: &%s) {", readout(l, part), goRecvType(l)))
			w.Open()
		}
		open(0)
		values := []string{"n.s", "n.l.iter().sum()", "n.kids[1].s"}
		if l.Name == "string" {
			values = []string{"&n.s", "&n.l.concat()", "&n.kids[1].s"}
		}
		for j := 0; j < d+RecvWindow; j++ {
			if j > 0 {
				w.Line("n = &n.kids[0];")
				if part := rustUnitFile(j, o.PerFile); part != rustUnitFile(j-1, o.PerFile) {
					w.Line(readout(l, part) + "(n);")
					w.Close()
					w.Line("}")
					open(part)
				}
			}
			for i, v := range values {
				id := 3*j + i
				sinkPos[l.Name][id] = w.Tok(l.Sink + "(").At("readout.rs")
				w.Tok(fmt.Sprintf("%d, %s);", id, v))
				w.End()
			}
		}
		w.Close()
		w.Line("}")
	}

	calls := map[string][]string{}
	counts := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		c := []string{fmt.Sprintf("let mut root = crate::tree::%sbuild(%d)", l.Prefix, d+RecvWindow)}
		for f := 0; f < files; f++ {
			c = append(c, fmt.Sprintf("crate::%s::%sd%d(&mut root)", rustMod(f), l.Prefix, f))
		}
		calls[l.Name] = append(c, fmt.Sprintf("crate::readout::%sreadout(&root)", l.Prefix))
		counts[l.Name] = sh.Sources(o.N)
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = readout(l, rustUnitFile(r.SinkID/3, o.PerFile))
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustRecvTree(lanes), Source{"readout.rs", w.Bytes()}, rustRun(calls, counts))
	srcs = append(srcs, rustSupportMods(append(mods, "tree", "readout"))...)
	nl := len(lanes)
	c := Counts{Functions: (sh.Functions(o.N) + files + parts - 1) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustRecvLit is the constant argument of put: the string lane passes an owned String.
func rustRecvLit(l Lane) string {
	if l.Name == "string" {
		return l.Lit + ".to_string()"
	}
	return l.Lit
}

// rustRecvTree is tree.rs. A String is moved by a write, so put of the string lane clones the values it writes in the loop.
func rustRecvTree(lanes []Lane) Source {
	w := &Writer{Indent: "    "}
	for i, l := range lanes {
		t, p := goRecvType(l), l.Prefix
		a, b, zero := "a", "b", l.Zero
		if l.Name == "string" {
			a, b, zero = "a.clone()", "b.clone()", "String::new()"
		}
		node := func(kids string) string {
			return fmt.Sprintf("Box::new(%s { kids: %s, s: %s, l: Vec::new() })", t, kids, zero)
		}
		if i > 0 {
			w.Line("")
		}
		w.Line(fmt.Sprintf("pub struct %s {", t))
		w.Open()
		w.Line(fmt.Sprintf("pub kids: Vec<Box<%s>>,", t))
		w.Line(fmt.Sprintf("pub s: %s,", l.Type))
		w.Line(fmt.Sprintf("pub l: Vec<%s>,", l.Type))
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("impl %s {", t))
		w.Open()
		w.Line(fmt.Sprintf("pub fn put(mut self: &mut Self, a: %s, b: %s, steps: usize) {", l.Type, l.Type))
		w.Open()
		w.Line("for _ in 0..steps {")
		w.Open()
		w.Line(fmt.Sprintf("self.s = %s;", a))
		w.Line(fmt.Sprintf("self.l.push(%s);", b))
		w.Line("if self.kids.is_empty() {")
		w.Line("    return;")
		w.Line("}")
		w.Line("self = &mut self.kids[0];")
		w.Close()
		w.Line("}")
		w.Close()
		w.Line("}")
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("pub fn %sbuild(nodes: usize) -> Box<%s> {", p, t))
		w.Open()
		w.Line(fmt.Sprintf("let mut root = %s;", node("Vec::new()")))
		w.Line(fmt.Sprintf("let mut n: &mut %s = &mut root;", t))
		w.Line("for _ in 0..nodes {")
		w.Open()
		w.Line(fmt.Sprintf("n.kids = vec![%s, %s];", node("Vec::new()"), node("Vec::new()")))
		w.Line("n = &mut n.kids[0];")
		w.Close()
		w.Line("}")
		w.Line("root")
		w.Close()
		w.Line("}")
	}
	return Source{"tree.rs", w.Bytes()}
}
