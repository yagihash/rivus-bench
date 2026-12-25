package scale

import (
	"fmt"
	"slices"
)

func init() {
	RegisterShape("go", "tostring", goTostring)
}

// goTostringLane is what one lane of tostring is made of: the interface of the pool, its method and the joined value.
type goTostringLane struct {
	Lane
	iface, method string
}

func goTostringLanes(o Options) (ls []goTostringLane) {
	for _, l := range goLanes(o) {
		if l.Name == "int" {
			ls = append(ls, goTostringLane{l, l.Prefix + "Numer", "Num"})
		} else {
			ls = append(ls, goTostringLane{l, "fmt.Stringer", "String"})
		}
	}
	return
}

// goTostring renders tostring (see tostring in shapes.go for the program). For each lane (string lane s_C<i>, ...), the unit files
// have class C<i> with its method and bucket<i>, which calls its places; a bucket of more than hookPart places calls part functions
// of hookPart places each. The sites files have the places, PerFile to a file. drive.go has the driver and, above part functions of
// hookPart units (goHookPhase), build, which makes the objects, run, which calls the buckets, and quiet, which calls the quiet
// classes directly.
func goTostring(o Options) (Program, error) {
	sh := tostring(o.Knobs)
	n, places, mixed := o.N, o.knob("places"), o.knob("mixed")
	lanes := goTostringLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	funcOf := map[string]map[int]string{}  // lane -> sink id -> the function that records it
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name], funcOf[l.Name] = map[int]string{}, map[int]string{}, map[int]string{}
	}

	// header is the start of a file: fmt is imported for the string lane, whose interface is fmt.Stringer.
	header := func() *Writer {
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		if slices.ContainsFunc(lanes, func(l goTostringLane) bool { return l.Name == "string" }) {
			w.Line("")
			w.Line(`import "fmt"`)
		}
		return w
	}
	block := func(w *Writer, head string, body func()) {
		w.Line("")
		w.Line(head + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}
	funcs := 0 // the functions of all lanes besides those of the shape's table

	var srcs []Source
	for f := 0; f < goFiles(n, o.PerFile); f++ {
		name := goUnitFile(f)
		w := header()
		for i := f * o.PerFile; i < n && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				p, t := l.Prefix, l.Type
				typ := fmt.Sprintf("%sC%d", p, i)
				block(w, fmt.Sprintf("type %s struct", typ), func() { w.Line("v " + t) })
				block(w, fmt.Sprintf("func (c *%s) %s() %s", typ, l.method, t), func() {
					if tostringQuiet(i) {
						w.Line("return " + l.Lit)
					} else {
						w.Line("return c.v")
					}
				})

				bucket := fmt.Sprintf("%sbucket%d", p, i)
				funcOf[l.Name][i] = bucket
				calls := tostringPlaces(n, places, i)
				add := func(calls []int) {
					w.Line("v := " + l.Zero)
					for _, q := range calls {
						w.Line(fmt.Sprintf("v += %ssite%d(pool, %d)", p, q, i))
					}
				}
				var parts []string
				if len(calls) > hookPart {
					for part := range slices.Chunk(calls, hookPart) {
						fn := fmt.Sprintf("%s_part%d", bucket, len(parts))
						parts = append(parts, fn)
						block(w, fmt.Sprintf("func %s(pool []%s) %s", fn, l.iface, t), func() {
							add(part)
							w.Line("return v")
						})
					}
					funcs += len(parts)
				}
				block(w, fmt.Sprintf("func %s(pool []%s)", bucket, l.iface), func() {
					if parts == nil {
						add(calls)
					} else {
						w.Line("v := " + l.Zero)
						for _, fn := range parts {
							w.Line("v += " + fn + "(pool)")
						}
					}
					sinkPos[l.Name][i] = w.Tok(l.Sink + "(").At(name)
					w.Tok(fmt.Sprintf("%d, v)", i))
					w.End()
				})
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	for f := 0; f < goFiles(places, o.PerFile); f++ {
		w := header()
		for q := f * o.PerFile; q < places && goFileOf(q, o.PerFile) == f; q++ {
			for _, l := range lanes {
				block(w, fmt.Sprintf("func %ssite%d(pool []%s, b int) %s", l.Prefix, q, l.iface, l.Type), func() {
					w.Line("s := " + l.Zero)
					w.Line(fmt.Sprintf("for j := range %d {", mixed))
					w.Line(fmt.Sprintf("\ts += pool[(b+j)%%%d].%s()", n, l.method))
					w.Line("}")
					w.Line("return s")
				})
			}
		}
		srcs = append(srcs, Source{fmt.Sprintf("sites%04d.go", f), w.Bytes()})
	}

	drive := header()
	var quiet []int // the quiet classes
	for i := range n {
		if tostringQuiet(i) {
			quiet = append(quiet, i)
		}
	}
	for _, l := range lanes {
		p := l.Prefix
		if l.Name == "int" {
			drive.Line("")
			drive.Line(fmt.Sprintf("type %s interface{ %s() int }", l.iface, l.method))
		}
		// phase writes a phase over count items, hookPart to a part, and returns its root.
		phase := func(name string, count int, body func(k int)) string {
			root, made := goHookPhase(drive, p+name, "pool []"+l.iface, "pool", goFiles(count, hookPart), func(part int) {
				for k := part * hookPart; k < min(count, (part+1)*hookPart); k++ {
					body(k)
				}
			})
			funcs += made
			return root
		}
		build := phase("build", n, func(i int) {
			target := fmt.Sprintf("pool[%d]", i)
			if tostringOverwritten(i) {
				target = fmt.Sprintf("o%d", i)
				drive.Tok(target + " := ")
			} else {
				drive.Tok(target + " = ")
			}
			drive.Tok(fmt.Sprintf("&%sC%d{v: ", p, i))
			srcPos[l.Name][i] = drive.Tok(l.Source + "(").At("drive.go")
			drive.Tok(fmt.Sprintf("%d)}", i))
			drive.End()
			if tostringOverwritten(i) {
				drive.Line(fmt.Sprintf("%s.v = %s", target, l.Lit))
				drive.Line(fmt.Sprintf("pool[%d] = %s", i, target))
			}
		})
		run := phase("run", n, func(i int) { drive.Line(fmt.Sprintf("%sbucket%d(pool)", p, i)) })
		direct := phase("quiet", len(quiet), func(k int) {
			i := quiet[k]
			sink := tostringQuietSink(n, i)
			sinkPos[l.Name][sink] = drive.Tok(l.Sink + "(").At("drive.go")
			drive.Tok(fmt.Sprintf("%d, pool[%d].%s())", sink, i, l.method))
			drive.End()
			funcOf[l.Name][sink] = fmt.Sprintf("%squiet%d", p, k/hookPart)
		})
		block(drive, fmt.Sprintf("func %sdrive()", p), func() {
			drive.Line(fmt.Sprintf("pool := make([]%s, %d)", l.iface, n))
			for _, root := range []string{build, run, direct} {
				drive.Line(root + "(pool)")
			}
		})
		funcs++
	}

	run := goRun(goLanes(o), sh.Sources(n), nil, func(l Lane) []string { return []string{l.Prefix + "drive()"} })
	srcs = append(srcs, Source{"drive.go", drive.Bytes()}, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = funcOf[l.Name][r.SinkID]
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	types := sh.Types(n) * nl
	if slices.ContainsFunc(lanes, func(l goTostringLane) bool { return l.Name == "int" }) {
		types++ // Numer
	}
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: types, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}
