package scale

import "fmt"

func init() { RegisterShape("dart", "recclosure", dartRecclosure) }

// dartRecclosure is `recclosure` (see recclosure in shapes.go): copy i has the class Node<i> (string lane s_Node<i>) with the
// F fields a0..a(F-1), next, later and the method read, and the unit u<i>.
func dartRecclosure(o Options) (Program, error) {
	lanes := dartLanes(o)
	files := dartSplit(o.N, o.PerFile)
	f := o.knob("fields")
	src, sink := map[string]map[int]string{}, map[string]map[int]string{}
	var srcs []Source
	for fi := 0; fi < files; fi++ {
		w := &Writer{Indent: "  "}
		file := dartUnitFile(fi)
		w.Line("import 'bench.dart';")
		for i := fi * o.PerFile; i < o.N && i < (fi+1)*o.PerFile; i++ {
			for _, l := range lanes {
				if src[l.Name] == nil {
					src[l.Name], sink[l.Name] = map[int]string{}, map[int]string{}
				}
				node := fmt.Sprintf("%sNode%d", l.Prefix, i)
				w.Line("")
				w.Line("class " + node + " {")
				w.Open()
				for a := range f {
					w.Line(fmt.Sprintf("%s a%d = %s;", l.Type, a, l.Zero))
				}
				w.Line(node + "? next;")
				w.Line("void Function()? later;")
				w.Line("")
				w.Line(fmt.Sprintf("%s read(%s other, int left) {", l.Type, node))
				w.Open()
				for a := range f {
					w.Line(fmt.Sprintf("final a%d = this.a%d;", a, a))
				}
				w.Line("final nx = this.next;")
				w.Line("other.later = () {")
				w.Open()
				for a := range f {
					w.Line(fmt.Sprintf("other.a%d = a%d;", a, a))
				}
				w.Line("this.next = nx;")
				w.Close()
				w.Line("};")
				w.Line("if (left > 0) {")
				w.Open()
				w.Line(fmt.Sprintf("other.read(%s(), left - 1);", node))
				w.Close()
				w.Line("}")
				w.Line("return a0;")
				w.Close()
				w.Line("}")
				w.Close()
				w.Line("}")

				w.Line("")
				w.Line(fmt.Sprintf("void %su%d() {", l.Prefix, i))
				w.Open()
				for at, obj := range []struct{ val, name string }{{"k", "n"}, {"j", "m"}} {
					w.Tok("final " + obj.val + " = ")
					src[l.Name][2*i+at] = w.Tok(fmt.Sprintf("%s(%d)", l.Source, 2*i+at)).At(file)
					w.Tok(";")
					w.End()
					w.Line(fmt.Sprintf("final %s = %s();", obj.name, node))
					for a := range f {
						w.Line(fmt.Sprintf("%s.a%d = %s;", obj.name, a, obj.val))
					}
				}
				w.Line("n.next = m;")
				sink[l.Name][i] = w.Tok(l.Sink + "(").At(file)
				w.Tok(fmt.Sprintf("%d, n.read(n, %d));", i, recclosureDepth))
				w.End()
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	sh, _ := ShapeByName("recclosure")
	run := dartRunEntries(files, lanes, sh.Sources(o.N), func(l Lane) (c []string) {
		for i := range o.N {
			c = append(c, fmt.Sprintf("%su%d();", l.Prefix, i))
		}
		return
	})
	srcs = append(srcs, Source{"bench.dart", []byte(dartBench)}, run)
	var rows []Flow
	for _, l := range lanes {
		rows = append(rows, dartRows("recclosure", o.N, l, src[l.Name], sink[l.Name], func(j int) string { return fmt.Sprintf("%su%d", l.Prefix, j) })...)
	}
	n := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * n, Types: sh.Types(o.N) * n, Sources: sh.Sources(o.N) * n, Sinks: sh.Sinks(o.N) * n}
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: c}}, nil
}
