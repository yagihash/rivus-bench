package scale

import "fmt"

func init() {
	RegisterShape("go", "treewalk", goTreewalk)
}

// goTreewalk renders treewalk. For each lane there is the interface Part (string lane s_Part) and, in the unit files, kind i as the
// type K<i> with the references left, right and parent (nil when the tree has no such part), its methods Each, which passes each
// reference that is set to the callback, and Walk, which holds the kind's source and sink, and link, which wires the references.
// run.go is the driver: it builds the N parts, links them and calls Walk on part 0.
func goTreewalk(o Options) (Program, error) {
	sh := treewalk()
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	units := sh.Units(o.N)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}
	var srcs []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for _, l := range lanes {
			if f == 0 {
				w.Line("")
				w.Line(fmt.Sprintf("type %sPart interface {", l.Prefix))
				w.Open()
				w.Line(fmt.Sprintf("Each(f func(%sPart))", l.Prefix))
				w.Line(fmt.Sprintf("Walk(x %s) %s", l.Type, l.Type))
				w.Close()
				w.Line("}")
			}
			for i := f * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == f; i++ {
				goTreeKind(w, l, o.N, i, units[i], name, srcPos[l.Name], sinkPos[l.Name])
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	run := goRun(lanes, sh.Sources(o.N), nil, func(l Lane) (c []string) {
		p := l.Prefix
		for i := 0; i < o.N; i++ {
			own := ""
			if treeDead(o.N, i) {
				own = "own: " + goTreeConst(l, i)
			}
			c = append(c, fmt.Sprintf("k%d := &%sK%d{%s}", i, p, i, own))
		}
		c = append(c, fmt.Sprintf("parts := []%sPart{", p))
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("\tk%d,", i))
		}
		c = append(c, "}")
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("k%d.link(parts)", i))
		}
		return append(c, fmt.Sprintf("parts[0].Walk(%s)", l.Zero))
	})
	srcs = append(srcs, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%sK%d.Walk", l.Prefix, r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	// The driver is one function per lane on top of those of the kinds.
	c := Counts{Functions: (sh.Functions(o.N) + 1) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// goTreeConst is the constant of kind i.
func goTreeConst(l Lane, i int) string {
	if l.Name == "string" {
		return fmt.Sprintf(`"%d"`, 10+i)
	}
	return fmt.Sprint(10 + i)
}

// goTreeKind writes kind i of n with its methods, and records the positions of its source (unit.Sources, if any) and sink. A live
// kind adds its source to the value; a dead kind takes its source into the field spare, which nothing reads, adds its constant and
// records its field own; the other kinds add their constant.
func goTreeKind(w *Writer, l Lane, n, i int, unit Unit, file string, srcPos, sinkPos map[int]string) {
	p, dead := l.Prefix, treeDead(n, i)
	typ := fmt.Sprintf("%sK%d", p, i)
	field := func(name, t string) { w.Line(fmt.Sprintf("%-6s %s", name, t)) }
	method := func(sig string, body func()) {
		w.Line("")
		w.Line(fmt.Sprintf("func (k *%s) %s {", typ, sig))
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}
	source := func(before string) {
		id := unit.Sources[0]
		w.Tok(before)
		srcPos[id] = w.Tok(l.Source + "(").At(file)
		w.Tok(fmt.Sprintf("%d)", id))
		w.End()
	}

	w.Line("")
	w.Line(fmt.Sprintf("type %s struct {", typ))
	w.Open()
	for _, ref := range []string{"left", "right", "parent"} {
		field(ref, p+"Part")
	}
	field("done", "bool")
	if dead {
		field("spare", l.Type)
		field("own", l.Type)
	}
	w.Close()
	w.Line("}")

	method(fmt.Sprintf("Each(f func(%sPart))", p), func() {
		for _, ref := range []string{"left", "right", "parent"} {
			w.Line(fmt.Sprintf("if k.%s != nil {", ref))
			w.Line(fmt.Sprintf("\tf(k.%s)", ref))
			w.Line("}")
		}
	})

	method(fmt.Sprintf("Walk(x %s) %s", l.Type, l.Type), func() {
		w.Line("if k.done {")
		w.Line("\treturn x")
		w.Line("}")
		w.Line("k.done = true")
		recorded := "r"
		switch {
		case dead:
			source("k.spare = ")
			w.Line("r := " + l.Step("x", goTreeDigits(i)))
			recorded = "k.own"
		case len(unit.Sources) > 0:
			source("r := x + ")
		default:
			w.Line("r := " + l.Step("x", goTreeDigits(i)))
		}
		sinkPos[i] = w.Tok(l.Sink + "(").At(file)
		w.Tok(fmt.Sprintf("%d, %s)", i, recorded))
		w.End()
		w.Line(fmt.Sprintf("k.Each(func(ch %sPart) { r = ch.Walk(r) })", p))
		w.Line("return r")
	})

	method(fmt.Sprintf("link(parts []%sPart)", p), func() {
		if c := 2*i + 1; c < n {
			w.Line(fmt.Sprintf("k.left = parts[%d]", c))
		}
		if c := 2*i + 2; c < n {
			w.Line(fmt.Sprintf("k.right = parts[%d]", c))
		}
		if i > 0 {
			w.Line(fmt.Sprintf("k.parent = parts[%d]", (i-1)/2))
		}
	})
}

// goTreeDigits is the constant of kind i as Lane.Step takes it (without quotes).
func goTreeDigits(i int) string { return fmt.Sprint(10 + i) }
