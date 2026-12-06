package scale

import "fmt"

func init() {
	RegisterShape("go", "nest", goNest)
}

// goNest renders nest (PLAN §1.6): types T0..TN, T_i holding a pointer to T_(i-1) (inner) and an own value v. The types are the units
// and go in the unit files. build.go has build, which makes the object from the inside out with source i in level i, and read, which
// goes down one level at a time through locals and sinks level j's v as sink j.
func goNest(o Options) (Program, error) {
	shape, _ := ShapeByName("nest")
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	var srcs []Source
	for f := 0; f < goFiles(o.N+1, o.PerFile); f++ {
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i <= o.N && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				w.Line("")
				if i == 0 {
					w.Line(fmt.Sprintf("type %sT0 struct{ v %s }", l.Prefix, l.Type))
					continue
				}
				w.Line(fmt.Sprintf("type %sT%d struct {", l.Prefix, i))
				w.Open()
				w.Line(fmt.Sprintf("inner *%sT%d", l.Prefix, i-1))
				w.Line("v " + l.Type)
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{goUnitFile(f), w.Bytes()})
	}

	n := o.N
	srcAt := map[string][]string{}
	sinkAt := map[string][]string{}
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	for _, l := range lanes {
		p := l.Prefix
		top := fmt.Sprintf("t%d", n)
		srcAt[l.Name] = make([]string, n+1)
		sinkAt[l.Name] = make([]string, n+1)
		w.Line("")
		w.Line(fmt.Sprintf("func %sbuild() *%sT%d {", p, p, n))
		w.Open()
		for i := 0; i <= n; i++ {
			switch i {
			case 0:
				w.Tok(fmt.Sprintf("t0 := &%sT0{v: ", p))
			case n:
				w.Tok(fmt.Sprintf("return &%sT%d{inner: t%d, v: ", p, i, i-1))
			default:
				w.Tok(fmt.Sprintf("t%d := &%sT%d{inner: t%d, v: ", i, p, i, i-1))
			}
			srcAt[l.Name][i] = w.Tok(l.Source + "(").At("build.go")
			w.Tok(fmt.Sprintf("%d)}", i))
			w.End()
		}
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("func %sread(%s *%sT%d) {", p, top, p, n))
		w.Open()
		prev := top
		for i := n - 1; i >= 0; i-- {
			w.Line(fmt.Sprintf("d%d := %s.inner", i, prev))
			prev = fmt.Sprintf("d%d", i)
		}
		for j := n; j >= 0; j-- {
			v := fmt.Sprintf("d%d", j)
			if j == n {
				v = top
			}
			sinkAt[l.Name][j] = w.Tok(l.Sink + "(").At("build.go")
			w.Tok(fmt.Sprintf("%d, %s.v)", j, v))
			w.End()
		}
		w.Close()
		w.Line("}")
	}
	srcs = append(srcs, Source{"build.go", w.Bytes()})
	run := goRun(lanes, n+1, nil, func(l Lane) []string {
		return []string{fmt.Sprintf("%sread(%sbuild())", l.Prefix, l.Prefix)}
	})
	srcs = append(srcs, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range shape.Rows(n, l.Name) {
			r.Func = l.Prefix + "read"
			r.Source = srcAt[l.Name][r.SrcID]
			r.Sink = sinkAt[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: shape.Functions(n) * nl, Types: shape.Types(n) * nl, Sources: shape.Sources(n) * nl, Sinks: shape.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}
