package scale

import (
	"fmt"
	"slices"
)

func init() {
	RegisterShape("dart", "tostring", dartTostring)
}

// dartTostring renders tostring (see tostring in shapes.go for the program), as goTostring does. The methods are the two that every
// Dart object has, toString for the string lane and hashCode for the int lane, so the pool is a List<Object?> and no type is added.
// The unit files have, for unit i and each lane, the class C<i> with its method and bucket<i>, which calls its places (string lane
// s_C<i>, ...); a bucket of more than hookPart places calls part functions of hookPart places each. The sites files have the places,
// PerFile to a file, and a unit file imports those its buckets call. drive.dart has the driver and, above part functions of hookPart
// units (dartHookPhase), build, which makes the objects, run, which calls the buckets, and quiet, which calls the quiet classes
// directly.
func dartTostring(o Options) (Program, error) {
	sh := tostring(o.Knobs)
	n, places, mixed := o.N, o.knob("places"), o.knob("mixed")
	lanes := dartLanes(o)
	method := func(l Lane) string {
		if l.Name == "int" {
			return "hashCode"
		}
		return "toString()"
	}
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	funcOf := map[string]map[int]string{}  // lane -> sink id -> the function that records it
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name], funcOf[l.Name] = map[int]string{}, map[int]string{}, map[int]string{}
	}

	block := func(w *Writer, head string, body func()) {
		w.Line("")
		w.Line(head + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}
	siteFile := func(f int) string { return fmt.Sprintf("sites%04d.dart", f) }
	funcs := 0 // the functions of all lanes besides those of the shape's table

	var srcs []Source
	var unitPaths []string
	for f := 0; f < dartSplit(n, o.PerFile); f++ {
		name := dartUnitFile(f)
		unitPaths = append(unitPaths, name)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		var sites []int // the sites files the buckets of this file call
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, q := range tostringPlaces(n, places, i) {
				sites = append(sites, q/o.PerFile)
			}
		}
		slices.Sort(sites)
		for _, s := range slices.Compact(sites) {
			w.Line(fmt.Sprintf("import '%s';", siteFile(s)))
		}
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				p, t := l.Prefix, l.Type
				typ := fmt.Sprintf("%sC%d", p, i)
				block(w, "class "+typ, func() {
					w.Line(typ + "(this.v);")
					w.Line(t + " v;")
					w.Line("")
					w.Line("@override")
					value := "v"
					if tostringQuiet(i) {
						value = l.Lit
					}
					if l.Name == "int" {
						w.Line(fmt.Sprintf("%s get hashCode => %s;", t, value))
					} else {
						w.Line(fmt.Sprintf("%s toString() => %s;", t, value))
					}
				})

				bucket := fmt.Sprintf("%sbucket%d", p, i)
				funcOf[l.Name][i] = bucket
				calls := tostringPlaces(n, places, i)
				add := func(calls []int) {
					w.Line("var v = " + l.Zero + ";")
					for _, q := range calls {
						w.Line(fmt.Sprintf("v += %ssite%d(pool, %d);", p, q, i))
					}
				}
				var parts []string
				if len(calls) > hookPart {
					for part := range slices.Chunk(calls, hookPart) {
						fn := fmt.Sprintf("%s_part%d", bucket, len(parts))
						parts = append(parts, fn)
						block(w, fmt.Sprintf("%s %s(List<Object?> pool)", t, fn), func() {
							add(part)
							w.Line("return v;")
						})
					}
					funcs += len(parts)
				}
				block(w, fmt.Sprintf("void %s(List<Object?> pool)", bucket), func() {
					if parts == nil {
						add(calls)
					} else {
						w.Line("var v = " + l.Zero + ";")
						for _, fn := range parts {
							w.Line("v += " + fn + "(pool);")
						}
					}
					sinkPos[l.Name][i] = w.Tok(l.Sink + "(").At(name)
					w.Tok(fmt.Sprintf("%d, v);", i))
					w.End()
				})
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	for f := 0; f < dartSplit(places, o.PerFile); f++ {
		w := &Writer{Indent: "  "}
		for q := f * o.PerFile; q < places && q < (f+1)*o.PerFile; q++ {
			for _, l := range lanes {
				// no empty line before the first function of the file
				if q > f*o.PerFile || l.Name != lanes[0].Name {
					w.Line("")
				}
				w.Line(fmt.Sprintf("%s %ssite%d(List<Object?> pool, int b) {", l.Type, l.Prefix, q))
				w.Open()
				w.Line("var s = " + l.Zero + ";")
				w.Line(fmt.Sprintf("for (var j = 0; j < %d; j++) {", mixed))
				w.Line(fmt.Sprintf("  s += pool[(b + j) %% %d].%s;", n, method(l)))
				w.Line("}")
				w.Line("return s;")
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{siteFile(f), w.Bytes()})
	}

	drive := &Writer{Indent: "  "}
	drive.Line("import 'bench.dart';")
	for _, p := range unitPaths {
		drive.Line(fmt.Sprintf("import '%s';", p))
	}
	var quiet []int // the quiet classes
	for i := range n {
		if tostringQuiet(i) {
			quiet = append(quiet, i)
		}
	}
	for _, l := range lanes {
		p := l.Prefix
		// phase writes a phase over count items, hookPart to a part, and returns its root.
		phase := func(name string, count int, body func(k int)) string {
			root, made := dartHookPhase(drive, p+name, "List<Object?> pool", "pool", dartSplit(count, hookPart), func(part int) {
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
				drive.Tok("final ")
			}
			drive.Tok(fmt.Sprintf("%s = %sC%d(", target, p, i))
			srcPos[l.Name][i] = drive.Tok(l.Source + "(").At("drive.dart")
			drive.Tok(fmt.Sprintf("%d));", i))
			drive.End()
			if tostringOverwritten(i) {
				drive.Line(fmt.Sprintf("%s.v = %s;", target, l.Lit))
				drive.Line(fmt.Sprintf("pool[%d] = %s;", i, target))
			}
		})
		run := phase("run", n, func(i int) { drive.Line(fmt.Sprintf("%sbucket%d(pool);", p, i)) })
		direct := phase("quiet", len(quiet), func(k int) {
			i := quiet[k]
			sink := tostringQuietSink(n, i)
			sinkPos[l.Name][sink] = drive.Tok(l.Sink + "(").At("drive.dart")
			drive.Tok(fmt.Sprintf("%d, pool[%d].%s);", sink, i, method(l)))
			drive.End()
			funcOf[l.Name][sink] = fmt.Sprintf("%squiet%d", p, k/hookPart)
		})
		block(drive, fmt.Sprintf("void %sdrive()", p), func() {
			drive.Line(fmt.Sprintf("final pool = List<Object?>.filled(%d, null);", n))
			for _, root := range []string{build, run, direct} {
				drive.Line(root + "(pool);")
			}
		})
		funcs++
	}

	run := dartRunPaths([]string{"drive.dart"}, lanes, sh.Sources(n), func(l Lane) []string { return []string{l.Prefix + "drive();"} })
	srcs = append(srcs, Source{"drive.dart", drive.Bytes()}, Source{"bench.dart", []byte(dartBench)}, run)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = funcOf[l.Name][r.SinkID]
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}
