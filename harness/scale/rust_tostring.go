package scale

import (
	"fmt"
	"slices"
	"strings"
)

func init() {
	RegisterShape("rust", "tostring", rustTostring)
}

// rustTostring renders tostring (see tostring in shapes.go for the program), as goTostring does. The pool of the string lane is of
// &dyn fmt::Display, whose method is to_string; that of the int lane is of &dyn Numer, a trait of drive.rs with the method num. The
// unit files have, for unit i and each lane, the struct C<i> with its impl and bucket<i>, which calls its places (string lane
// S_C<i> and s_bucket<i>); a bucket of more than hookPart places calls part functions of hookPart places each. The sites files have
// the places, PerFile to a file, and a unit file uses those its buckets call. drive.rs has the driver and, above part functions of
// hookPart units (rustHookPhase), build, which makes the objects, run, which calls the buckets, and quiet, which calls the quiet
// classes directly. The driver owns the objects in a Vec of boxes and makes the pool of references to them.
func rustTostring(o Options) (Program, error) {
	sh := tostring(o.Knobs)
	n, places, mixed := o.N, o.knob("places"), o.knob("mixed")
	lanes := rustLanes(o)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	funcOf := map[string]map[int]string{}  // lane -> sink id -> the function that records it
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name], funcOf[l.Name] = map[int]string{}, map[int]string{}, map[int]string{}
	}
	hasInt := slices.ContainsFunc(lanes, func(l Lane) bool { return l.Name == "int" })
	hasString := slices.ContainsFunc(lanes, func(l Lane) bool { return l.Name == "string" })

	trait := func(l Lane) string {
		if l.Name == "int" {
			return "Numer"
		}
		return "fmt::Display"
	}
	poolType := func(l Lane) string { return "&[&dyn " + trait(l) + "]" }
	method := func(l Lane) string {
		if l.Name == "int" {
			return "num"
		}
		return "to_string"
	}
	// traitUses are the lines that name the traits of the lanes.
	traitUses := func(w *Writer) {
		if hasString {
			w.Line("use std::fmt;")
		}
		if hasInt {
			w.Line("use crate::drive::Numer;")
		}
	}
	block := func(w *Writer, head string, body func()) {
		w.Line("")
		w.Line(head + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}
	siteMod := func(f int) string { return fmt.Sprintf("sites%04d", f) }
	funcs := 0 // the functions of all lanes besides those of the shape's table

	var srcs []Source
	var unitMods []string
	for f := 0; f < rustFiles(n, o.PerFile); f++ {
		name := rustFile(f)
		unitMods = append(unitMods, rustMod(f))
		w := &Writer{Indent: "    "}
		var sinks []string
		for _, l := range lanes {
			sinks = append(sinks, l.Sink)
		}
		w.Line("use crate::" + rustUseList("bench", sinks) + ";")
		traitUses(w)
		var sites []int // the sites files the buckets of this file call
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, q := range tostringPlaces(n, places, i) {
				sites = append(sites, rustUnitFile(q, o.PerFile))
			}
		}
		slices.Sort(sites)
		for _, s := range slices.Compact(sites) {
			w.Line("use crate::" + siteMod(s) + "::*;")
		}
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				p, t := l.Prefix, l.Type
				typ := fmt.Sprintf("%sC%d", strings.ToUpper(p), i)
				block(w, "pub struct "+typ, func() { w.Line("pub v: " + t + ",") })
				block(w, fmt.Sprintf("impl %s for %s", trait(l), typ), func() {
					head, value, quietValue := "fn num(&self) -> "+t, "self.v", l.Lit
					if l.Name == "string" {
						head, value = "fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result", "f.write_str(&self.v)"
						quietValue = "f.write_str(" + l.Lit + ")"
					}
					if tostringQuiet(i) {
						value = quietValue
					}
					w.Line(head + " {")
					w.Line("    " + value)
					w.Line("}")
				})

				bucket := fmt.Sprintf("%sbucket%d", p, i)
				funcOf[l.Name][i] = bucket
				calls := tostringPlaces(n, places, i)
				zero := rustTostringZero(l)
				add := func(calls []int) {
					w.Line("let mut v = " + zero + ";")
					for _, q := range calls {
						w.Line(fmt.Sprintf("v += %s%ssite%d(pool, %d);", ampOf(l), p, q, i))
					}
				}
				var parts []string
				if len(calls) > hookPart {
					for part := range slices.Chunk(calls, hookPart) {
						fn := fmt.Sprintf("%s_part%d", bucket, len(parts))
						parts = append(parts, fn)
						block(w, fmt.Sprintf("pub fn %s(pool: %s) -> %s", fn, poolType(l), t), func() {
							add(part)
							w.Line("v")
						})
					}
					funcs += len(parts)
				}
				block(w, fmt.Sprintf("pub fn %s(pool: %s)", bucket, poolType(l)), func() {
					if parts == nil {
						add(calls)
					} else {
						w.Line("let mut v = " + zero + ";")
						for _, fn := range parts {
							w.Line("v += " + ampOf(l) + fn + "(pool);")
						}
					}
					sinkPos[l.Name][i] = w.Tok(l.Sink + "(").At(name)
					w.Tok(fmt.Sprintf("%d, %sv);", i, ampOf(l)))
					w.End()
				})
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	var siteMods []string
	for f := 0; f < rustFiles(places, o.PerFile); f++ {
		siteMods = append(siteMods, siteMod(f))
		w := &Writer{Indent: "    "}
		traitUses(w)
		for q := f * o.PerFile; q < places && q < (f+1)*o.PerFile; q++ {
			for _, l := range lanes {
				block(w, fmt.Sprintf("pub fn %ssite%d(pool: %s, b: usize) -> %s", l.Prefix, q, poolType(l), l.Type), func() {
					w.Line("let mut s = " + rustTostringZero(l) + ";")
					w.Line(fmt.Sprintf("for j in 0..%d {", mixed))
					w.Line(fmt.Sprintf("    s += %spool[(b + j) %% %d].%s();", ampOf(l), n, method(l)))
					w.Line("}")
					w.Line("s")
				})
			}
		}
		srcs = append(srcs, Source{siteMod(f) + ".rs", w.Bytes()})
	}

	drive := &Writer{Indent: "    "}
	var sources, sinks []string
	for _, l := range lanes {
		sources, sinks = append(sources, l.Source), append(sinks, l.Sink)
	}
	if hasString {
		drive.Line("use std::fmt;")
	}
	drive.Line("use crate::" + rustUseList("bench", append(sinks, sources...)) + ";")
	for _, m := range unitMods {
		drive.Line("use crate::" + m + "::*;")
	}
	if hasInt {
		block(drive, "pub trait Numer", func() { drive.Line("fn num(&self) -> i64;") })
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
		phase := func(name, params, args string, count int, body func(k int)) string {
			root, made := rustHookPhase(drive, p+name, params, args, rustFiles(count, hookPart), func(part int) {
				for k := part * hookPart; k < min(count, (part+1)*hookPart); k++ {
					body(k)
				}
			})
			funcs += made
			return root
		}
		objs := "Vec<Box<dyn " + trait(l) + ">>"
		build := phase("build", "objs: &mut "+objs, "objs", n, func(i int) {
			head, tail := "objs.push(Box::new(", "}));"
			if tostringOverwritten(i) {
				head, tail = fmt.Sprintf("let mut o%d = ", i), "};"
			}
			drive.Tok(fmt.Sprintf("%s%sC%d { v: ", head, strings.ToUpper(p), i))
			srcPos[l.Name][i] = drive.Tok(l.Source + "(").At("drive.rs")
			drive.Tok(fmt.Sprintf("%d) %s", i, tail))
			drive.End()
			if tostringOverwritten(i) {
				lit := l.Lit
				if l.Name == "string" {
					lit += ".to_string()"
				}
				drive.Line(fmt.Sprintf("o%d.v = %s;", i, lit))
				drive.Line(fmt.Sprintf("objs.push(Box::new(o%d));", i))
			}
		})
		run := phase("run", "pool: "+poolType(l), "pool", n, func(i int) { drive.Line(fmt.Sprintf("%sbucket%d(pool);", p, i)) })
		direct := phase("quiet", "pool: "+poolType(l), "pool", len(quiet), func(k int) {
			i := quiet[k]
			sink := tostringQuietSink(n, i)
			sinkPos[l.Name][sink] = drive.Tok(l.Sink + "(").At("drive.rs")
			drive.Tok(fmt.Sprintf("%d, %spool[%d].%s());", sink, ampOf(l), i, method(l)))
			drive.End()
			funcOf[l.Name][sink] = fmt.Sprintf("%squiet%d", p, k/hookPart)
		})
		block(drive, fmt.Sprintf("pub fn %sdrive()", p), func() {
			drive.Line(fmt.Sprintf("let mut objs: %s = Vec::with_capacity(%d);", objs, n))
			drive.Line(build + "(&mut objs);")
			drive.Line("let pool: Vec<&dyn " + trait(l) + "> = objs.iter().map(|o| o.as_ref()).collect();")
			drive.Line(run + "(&pool);")
			drive.Line(direct + "(&pool);")
		})
		funcs++
	}

	calls := map[string][]string{}
	counts := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		calls[l.Name] = []string{"crate::drive::" + l.Prefix + "drive()"}
		counts[l.Name] = sh.Sources(n)
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = funcOf[l.Name][r.SinkID]
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, Source{"drive.rs", drive.Bytes()}, rustRun(calls, counts))
	srcs = append(srcs, rustSupportMods(append(append(unitMods, siteMods...), "drive"))...)
	nl := len(lanes)
	types := sh.Types(n) * nl
	if hasInt {
		types++ // Numer
	}
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: types, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustTostringZero is the empty value a lane joins to: the string lane joins to an owned String.
func rustTostringZero(l Lane) string {
	if l.Name == "string" {
		return "String::new()"
	}
	return l.Zero
}
