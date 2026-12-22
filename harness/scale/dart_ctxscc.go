package scale

import (
	"fmt"
	"slices"
)

func init() {
	RegisterShape("dart", "ctxscc", dartCtxscc)
}

// dartCtxscc renders ctxscc. In the unit files, function f<i> (string lane s_f<i>) makes its writes (ctxWrites) with addAll, then,
// while n > 0, calls f<i+1> with n-1, directly or from a closure over the context that the loop helper each runs (ctxClosureEdge), and
// makes the extra calls of -calls (ctxExtraCalls) with n-N, directly. ctx.dart has, for each lane, the context class, the helper, the
// reader of a set (sum; s_join, the sorted concatenation) and the driver, which holds every source and sink. A unit file imports
// ctx.dart and the unit files of the functions it calls.
func dartCtxscc(o Options) (Program, error) {
	sh := ctxscc(o.Knobs)
	fields, closures, calls := o.knob("fields"), o.knob("closures"), o.knob("calls")
	lanes := dartLanes(o)
	writes := ctxWrites(o.N, fields)
	var srcs []Source
	for f := 0; f < dartSplit(o.N, o.PerFile); f++ {
		first, end := f*o.PerFile, min(o.N, (f+1)*o.PerFile)
		var imports []int
		for i := first; i < end; i++ {
			for _, to := range append([]int{(i + 1) % o.N}, ctxExtraCalls(o.N, calls, i)...) {
				if g := to / o.PerFile; g != f {
					imports = append(imports, g)
				}
			}
		}
		slices.Sort(imports)
		w := &Writer{Indent: "  "}
		w.Line("import 'ctx.dart';")
		for _, g := range slices.Compact(imports) {
			w.Line(fmt.Sprintf("import '%s';", dartUnitFile(g)))
		}
		for _, l := range lanes {
			p, typ := l.Prefix, dartCtxType(l)
			for i := first; i < end; i++ {
				w.Line("")
				w.Line(fmt.Sprintf("void %sf%d(%s c, int n) {", p, i, typ))
				w.Open()
				for _, wr := range writes[i] {
					w.Line(fmt.Sprintf("c.%s.addAll(c.%s);", ctxFieldName(fields, wr.To), ctxFieldName(fields, wr.From)))
				}
				w.Line("if (n > 0) {")
				w.Open()
				next := fmt.Sprintf("%sf%d(c, n - 1)", p, (i+1)%o.N)
				if ctxClosureEdge(o.N, closures, i) {
					next = fmt.Sprintf("%seach(1, (_) => %s)", p, next)
				}
				w.Line(next + ";")
				for _, to := range ctxExtraCalls(o.N, calls, i) {
					w.Line(fmt.Sprintf("%sf%d(c, n - %d);", p, to, o.N))
				}
				w.Close()
				w.Line("}")
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{dartUnitFile(f), w.Bytes()})
	}

	ctx, srcPos, sinkPos := dartCtxFile(lanes, o.N, fields)
	run := dartRunPaths([]string{ctx.Name}, lanes, sh.Sources(o.N), func(l Lane) []string { return []string{l.Prefix + "drive();"} })
	srcs = append(srcs, ctx, Source{"bench.dart", []byte(dartBench)}, run)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = l.Prefix + "drive"
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	// The reader of a set and the driver are functions on top of those of the table.
	c := Counts{Functions: (sh.Functions(o.N) + 2) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// dartCtxType is the name of the context class of a lane: Ctx or S_Ctx.
func dartCtxType(l Lane) string { return dartTreePrefix(l) + "Ctx" }

// dartCtxFile is ctx.dart of n functions and f value fields, and the positions of the sources and the sinks
// of each lane, by id. The fields are named by ctxFieldName.
func dartCtxFile(lanes []Lane, n, f int) (Source, map[string]map[int]string, map[string]map[int]string) {
	const name = "ctx.dart"
	srcPos, sinkPos := map[string]map[int]string{}, map[string]map[int]string{}
	w := &Writer{Indent: "  "}
	w.Line("import 'bench.dart';")
	w.Line(fmt.Sprintf("import '%s';", dartUnitFile(0))) // the driver calls function 0
	for _, l := range lanes {
		p, typ, set := l.Prefix, dartCtxType(l), "Set<"+l.Type+">"
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
		block := func(head string, body func()) {
			w.Line("")
			w.Line(head + " {")
			w.Open()
			body()
			w.Close()
			w.Line("}")
		}
		block("class "+typ, func() {
			for j := range f + 2 {
				w.Line(fmt.Sprintf("%s %s = <%s>{};", set, ctxFieldName(f, j), l.Type))
			}
		})
		block(fmt.Sprintf("void %seach(int times, void Function(int) body)", p), func() {
			w.Line("for (var i = 0; i < times; i++) {")
			w.Line("  body(i);")
			w.Line("}")
		})
		read := "sum"
		if l.Name == "string" {
			read = p + "join"
			block(fmt.Sprintf("String %s(%s s)", read, set), func() {
				w.Line("return (s.toList()..sort()).join();")
			})
		} else {
			block(fmt.Sprintf("int %s(%s s)", read, set), func() {
				w.Line("var t = 0;")
				w.Line("for (final v in s) {")
				w.Line("  t += v;")
				w.Line("}")
				w.Line("return t;")
			})
		}
		block(fmt.Sprintf("void %sdrive()", p), func() {
			w.Line(fmt.Sprintf("final c = %s();", typ))
			for j := range f + 1 {
				w.Tok(fmt.Sprintf("c.%s.add(", ctxFieldName(f, j)))
				srcPos[l.Name][j] = w.Tok(l.Source + "(").At(name)
				w.Tok(fmt.Sprintf("%d));", j))
				w.End()
			}
			w.Line(fmt.Sprintf("c.w = <%s>{%s};", l.Type, l.Lit))
			w.Line(fmt.Sprintf("for (var r = 0; r < %d; r++) {", f))
			w.Line(fmt.Sprintf("  %sf0(c, %d);", p, n))
			w.Line("}")
			for j := range f + 2 {
				sinkPos[l.Name][j] = w.Tok(l.Sink + "(").At(name)
				w.Tok(fmt.Sprintf("%d, %s(c.%s));", j, read, ctxFieldName(f, j)))
				w.End()
			}
		})
	}
	return Source{name, w.Bytes()}, srcPos, sinkPos
}
