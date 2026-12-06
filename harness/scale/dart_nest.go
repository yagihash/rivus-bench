package scale

import "fmt"

func init() { RegisterShape("dart", "nest", dartNest) }

// dartNest is `nest` (PLAN §1.6): classes T0..TN, T_i holds the T_(i-1) as inner and an own v. build makes the whole object from
// the inside out with source i in level i; read goes down one level at a time through locals and sinks level j's v as sink j. The
// meaning table is ShapeTables["nest"]. The levels are the units: class T_i lives in file i/perFile; build and read are in the last
// file, which imports the others.
func dartNest(o Options) (Program, error) {
	lanes := dartLanes(o)
	levels := o.N + 1
	files := dartSplit(levels, o.PerFile)
	src, sink := map[string]map[int]string{}, map[string]map[int]string{}
	var srcs []Source
	for f := 0; f < files; f++ {
		w := &Writer{Indent: "  "}
		file := dartUnitFile(f)
		last := f == files-1
		if last {
			w.Line("import 'bench.dart';")
			for g := 0; g < f; g++ {
				w.Line(fmt.Sprintf("import '%s';", dartUnitFile(g)))
			}
		} else if f > 0 {
			w.Line(fmt.Sprintf("import '%s';", dartUnitFile(f-1)))
		}
		for i := f * o.PerFile; i < levels && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("class %sT%d {", l.Prefix, i))
				w.Open()
				ctor := "this.v"
				if i > 0 {
					w.Line(fmt.Sprintf("final %sT%d inner;", l.Prefix, i-1))
					ctor = "this.inner, this.v"
				}
				w.Line(fmt.Sprintf("final %s v;", l.Type))
				w.Line(fmt.Sprintf("%sT%d(%s);", l.Prefix, i, ctor))
				w.Close()
				w.Line("}")
			}
		}
		if last {
			for _, l := range lanes {
				if src[l.Name] == nil {
					src[l.Name], sink[l.Name] = map[int]string{}, map[int]string{}
				}
				p, top := l.Prefix, fmt.Sprintf("%sT%d", l.Prefix, o.N)
				w.Line("")
				w.Line(fmt.Sprintf("%s %sbuild() {", top, p))
				w.Open()
				for i := 0; i <= o.N; i++ {
					args := ""
					if i > 0 {
						args = fmt.Sprintf("%st%d, ", p, i-1)
					}
					decl := fmt.Sprintf("final %st%d = ", p, i)
					if i == o.N {
						decl = "return "
					}
					w.Tok(decl + fmt.Sprintf("%sT%d(%s", p, i, args))
					src[l.Name][i] = w.Tok(fmt.Sprintf("%s(%d)", l.Source, i)).At(file)
					w.Tok(");")
					w.End()
				}
				w.Close()
				w.Line("}")
				w.Line("")
				w.Line(fmt.Sprintf("void %sread(%s %st%d) {", p, top, p, o.N))
				w.Open()
				for i := o.N - 1; i >= 0; i-- {
					up := fmt.Sprintf("%st%d", p, o.N)
					if i < o.N-1 {
						up = fmt.Sprintf("%sd%d", p, i+1)
					}
					w.Line(fmt.Sprintf("final %sd%d = %s.inner;", p, i, up))
				}
				for j := o.N; j >= 0; j-- {
					v := fmt.Sprintf("%sd%d", p, j)
					if j == o.N {
						v = fmt.Sprintf("%st%d", p, o.N)
					}
					sink[l.Name][j] = w.Tok(l.Sink + "(").At(file)
					w.Tok(fmt.Sprintf("%d, %s.v);", j, v))
					w.End()
				}
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	srcs = append(srcs, Source{"bench.dart", []byte(dartBench)}, dartRunEntries(files, lanes, levels, func(l Lane) []string {
		return []string{fmt.Sprintf("%sread(%sbuild());", l.Prefix, l.Prefix)}
	}))
	var rows []Flow
	for _, l := range lanes {
		rows = append(rows, dartRows("nest", o.N, l, src[l.Name], sink[l.Name], func(int) string { return l.Prefix + "read" })...)
	}
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: n * 2, Types: n * levels, Sources: n * levels, Sinks: n * levels}}}, nil
}
