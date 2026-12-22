package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("dart", "treewalk", dartTreewalk)
}

// dartTreewalk renders treewalk. For each lane there is the abstract class Part (string lane S_Part, in the first unit file) and, in
// the unit files, kind i as the class K<i> with the references left, right and parent (null when the tree has no such part), its
// methods each, which passes each reference that is set to the callback, and walk, which holds the kind's source and sink, and
// link, which wires the references. A dead kind gets its field own from its constructor. run.dart is the driver: it builds the N
// parts, links them and calls walk on part 0.
func dartTreewalk(o Options) (Program, error) {
	sh := treewalk()
	lanes := dartLanes(o)
	units := sh.Units(o.N)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}
	files := dartSplit(o.N, o.PerFile)
	var paths []string
	var srcs []Source
	for f := 0; f < files; f++ {
		name := dartUnitFile(f)
		paths = append(paths, name)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		if f > 0 {
			w.Line(fmt.Sprintf("import '%s';", dartUnitFile(0)))
		}
		for _, l := range lanes {
			if f == 0 {
				p := dartTreePrefix(l)
				w.Line("")
				w.Line(fmt.Sprintf("abstract class %sPart {", p))
				w.Open()
				w.Line(fmt.Sprintf("void each(void Function(%sPart) f);", p))
				w.Line(fmt.Sprintf("%s walk(%s x);", l.Type, l.Type))
				w.Close()
				w.Line("}")
			}
			for i := f * o.PerFile; i < o.N && i < (f+1)*o.PerFile; i++ {
				dartTreeKind(w, l, o.N, i, units[i], name, srcPos[l.Name], sinkPos[l.Name])
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	run := dartRunPaths(paths, lanes, sh.Sources(o.N), func(l Lane) (c []string) {
		p := dartTreePrefix(l)
		for i := 0; i < o.N; i++ {
			own := ""
			if treeDead(o.N, i) {
				own = dartTreeConst(l, i)
			}
			c = append(c, fmt.Sprintf("final k%d = %sK%d(%s);", i, p, i, own))
		}
		c = append(c, fmt.Sprintf("final parts = <%sPart>[", p))
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("  k%d,", i))
		}
		c = append(c, "];")
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("k%d.link(parts);", i))
		}
		return append(c, fmt.Sprintf("parts[0].walk(%s);", l.Zero))
	})
	srcs = append(srcs, Source{"bench.dart", []byte(dartBench)}, run)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%sK%d.walk", dartTreePrefix(l), r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	// The driver is one function per lane on top of those of the kinds.
	c := Counts{Functions: (sh.Functions(o.N) + 1) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// dartTreePrefix is the prefix of the class names of a lane: "" or "S_".
func dartTreePrefix(l Lane) string { return strings.ToUpper(l.Prefix) }

// dartTreeConst is the constant of kind i as a literal of the lane.
func dartTreeConst(l Lane, i int) string {
	if l.Name == "string" {
		return fmt.Sprintf("'%d'", 10+i)
	}
	return fmt.Sprint(10 + i)
}

// dartTreeKind writes kind i of n with its methods, and records the positions of its source (unit.Sources, if any) and sink. A live
// kind adds its source to the value; a dead kind takes its source into the field spare, which nothing reads, adds its constant and
// records its field own; the other kinds add their constant.
func dartTreeKind(w *Writer, l Lane, n, i int, unit Unit, file string, srcPos, sinkPos map[int]string) {
	p, dead := dartTreePrefix(l), treeDead(n, i)
	typ := fmt.Sprintf("%sK%d", p, i)
	method := func(sig string, body func()) {
		w.Line("")
		w.Line(sig + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}
	source := func(before string) {
		id := unit.Sources[0]
		w.Tok(before)
		srcPos[id] = w.Tok(l.Source + "(").At(file)
		w.Tok(fmt.Sprintf("%d);", id))
		w.End()
	}
	// Step takes the constant of kind i without quotes.
	step := "var r = " + l.Step("x", fmt.Sprint(10+i)) + ";"

	w.Line("")
	w.Line(fmt.Sprintf("class %s extends %sPart {", typ, p))
	w.Open()
	for _, ref := range []string{"left", "right", "parent"} {
		w.Line(fmt.Sprintf("%sPart? %s;", p, ref))
	}
	w.Line("bool done = false;")
	if dead {
		w.Line(fmt.Sprintf("%s spare = %s;", l.Type, l.Zero))
		w.Line(fmt.Sprintf("final %s own;", l.Type))
		w.Line("")
		w.Line(typ + "(this.own);")
	}

	w.Line("")
	w.Line("@override")
	w.Line(fmt.Sprintf("void each(void Function(%sPart) f) {", p))
	w.Open()
	for _, ref := range []string{"left", "right", "parent"} {
		w.Line(fmt.Sprintf("if (%s != null) {", ref))
		w.Line(fmt.Sprintf("  f(%s!);", ref))
		w.Line("}")
	}
	w.Close()
	w.Line("}")

	w.Line("")
	w.Line("@override")
	w.Line(fmt.Sprintf("%s walk(%s x) {", l.Type, l.Type))
	w.Open()
	w.Line("if (done) {")
	w.Line("  return x;")
	w.Line("}")
	w.Line("done = true;")
	recorded := "r"
	switch {
	case dead:
		source("spare = ")
		w.Line(step)
		recorded = "own"
	case len(unit.Sources) > 0:
		source("var r = x + ")
	default:
		w.Line(step)
	}
	sinkPos[i] = w.Tok(l.Sink + "(").At(file)
	w.Tok(fmt.Sprintf("%d, %s);", i, recorded))
	w.End()
	w.Line("each((ch) => r = ch.walk(r));")
	w.Line("return r;")
	w.Close()
	w.Line("}")

	method(fmt.Sprintf("void link(List<%sPart> parts)", p), func() {
		if c := 2*i + 1; c < n {
			w.Line(fmt.Sprintf("left = parts[%d];", c))
		}
		if c := 2*i + 2; c < n {
			w.Line(fmt.Sprintf("right = parts[%d];", c))
		}
		if i > 0 {
			w.Line(fmt.Sprintf("parent = parts[%d];", (i-1)/2))
		}
	})
	w.Close()
	w.Line("}")
}
