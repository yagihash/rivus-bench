package scale

import "fmt"

func init() { RegisterShape("go", "recclosure", goRecclosure) }

// recclosureDepth is the number of remaining calls that the entry passes to read; it is part of the form, not a size flag.
const recclosureDepth = 2

// goRecclosure renders recclosure (see recclosure in shapes.go). Copy i has the type Node<i> (string lane s_Node<i>) with the F
// fields a0..a(F-1), next and later, the method read and the unit u<i>.
func goRecclosure(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	f := o.knob("fields")
	src, sink := map[string]map[int]string{}, map[string]map[int]string{}
	var srcs []Source
	for file := 0; file < goFiles(o.N, o.PerFile); file++ {
		name := goUnitFile(file)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := file * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == file; i++ {
			for _, l := range lanes {
				if src[l.Name] == nil {
					src[l.Name], sink[l.Name] = map[int]string{}, map[int]string{}
				}
				node := fmt.Sprintf("%sNode%d", l.Prefix, i)
				w.Line("")
				w.Line("type " + node + " struct {")
				w.Open()
				// the names are padded to the longest, "later", as gofmt aligns them
				for a := range f {
					w.Line(fmt.Sprintf("%-5s %s", fmt.Sprintf("a%d", a), l.Type))
				}
				w.Line("next  *" + node)
				w.Line("later func()")
				w.Close()
				w.Line("}")

				w.Line("")
				w.Line(fmt.Sprintf("func (n *%s) read(other *%s, left int) %s {", node, node, l.Type))
				w.Open()
				for a := range f {
					w.Line(fmt.Sprintf("a%d := n.a%d", a, a))
				}
				w.Line("nx := n.next")
				w.Line("other.later = func() {")
				w.Open()
				for a := range f {
					w.Line(fmt.Sprintf("other.a%d = a%d", a, a))
				}
				w.Line("n.next = nx")
				w.Close()
				w.Line("}")
				w.Line("if left > 0 {")
				w.Open()
				w.Line(fmt.Sprintf("other.read(&%s{}, left-1)", node))
				w.Close()
				w.Line("}")
				w.Line("return a0")
				w.Close()
				w.Line("}")

				w.Line("")
				w.Line(fmt.Sprintf("func %su%d() {", l.Prefix, i))
				w.Open()
				for at, obj := range []struct{ val, name string }{{"k", "n"}, {"j", "m"}} {
					w.Tok(obj.val + " := ")
					pos := w.Tok(l.Source + "(")
					w.Tok(fmt.Sprintf("%d)", 2*i+at))
					w.End()
					src[l.Name][2*i+at] = pos.At(name)
					w.Line(fmt.Sprintf("%s := &%s{}", obj.name, node))
					for a := range f {
						w.Line(fmt.Sprintf("%s.a%d = %s", obj.name, a, obj.val))
					}
				}
				w.Line("n.next = m")
				pos := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, n.read(n, %d))", i, recclosureDepth))
				w.End()
				sink[l.Name][i] = pos.At(name)
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	sh, _ := ShapeByName("recclosure")
	run := goRun(lanes, sh.Sources(o.N), nil, func(l Lane) (c []string) {
		for i := range o.N {
			c = append(c, fmt.Sprintf("%su%d()", l.Prefix, i))
		}
		return
	})
	srcs = append(srcs, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID)
			r.Source, r.Sink = src[l.Name][r.SrcID], sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}
