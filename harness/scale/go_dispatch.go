package scale

import "fmt"

func init() {
	RegisterShape("go", "dispatch", func(o Options) (Program, error) {
		if o.Pkgs > 1 {
			return goDispatchPkgs(o)
		}
		return goDispatch(o)
	})
	RegisterPkgs("go", "dispatch")
}

// goDispatch renders dispatch: an interface Op with one method, N types that implement it each with an own constant
// field, and N units that build implementation i as an Op and call apply with source i. The meaning table: source i reaches sink i
// through apply of implementation i only; the control of sink i is source (i+1) mod N. The interface is in the first unit file;
// the string lane's names start with s_.
func goDispatch(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	type at struct{ src, sink string }
	pos := map[string][]at{}
	var srcs []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for _, l := range lanes {
			if f == 0 {
				w.Line("")
				w.Line(fmt.Sprintf("type %sOp interface{ apply(x %s) %s }", l.Prefix, l.Type, l.Type))
			}
			for i := f * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == f; i++ {
				c := fmt.Sprint(10 + i)
				if l.Name == "string" {
					c = `"` + c + `"`
				}
				w.Line("")
				w.Line(fmt.Sprintf("type %sA%d struct{ c %s }", l.Prefix, i, l.Type))
				w.Line("")
				w.Line(fmt.Sprintf("func (a %sA%d) apply(x %s) %s { return x + a.c }", l.Prefix, i, l.Type, l.Type))
				w.Line("")
				w.Line(fmt.Sprintf("func %su%d() {", l.Prefix, i))
				w.Open()
				w.Line(fmt.Sprintf("var o %sOp = %sA%d{c: %s}", l.Prefix, l.Prefix, i, c))
				k := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, o.apply(", i))
				s := w.Tok(l.Source + "(")
				w.Tok(fmt.Sprintf("%d)))", i))
				w.End()
				w.Close()
				w.Line("}")
				pos[l.Name] = append(pos[l.Name], at{s.At(name), k.At(name)})
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	run := goRun(lanes, o.N, nil, func(l Lane) (c []string) {
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("%su%d()", l.Prefix, i))
		}
		return
	})
	srcs = append(srcs, Source{"bench.go", []byte(goBench)}, run, mod)

	var rows []Flow
	for _, l := range lanes {
		p := pos[l.Name]
		rows = append(rows, unitRows("dispatch", o.N, l.Name, l.Prefix, func(id int) string { return p[id].src }, func(id int) string { return p[id].sink })...)
	}
	sh, _ := ShapeByName("dispatch")
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: sh.Functions(o.N) * n, Types: sh.Types(o.N) * n, Sources: sh.Sources(o.N) * n, Sinks: sh.Sinks(o.N) * n}}}, nil
}
