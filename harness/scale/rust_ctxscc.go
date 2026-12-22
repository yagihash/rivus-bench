package scale

import (
	"fmt"
	"slices"
	"strings"
)

func init() {
	RegisterShape("rust", "ctxscc", rustCtxscc)
}

// rustCtxscc renders ctxscc. In the unit files, function f<i> (string lane s_f<i>) makes its writes (ctxWrites) with extend, then,
// while n > 0, calls f<i+1> with n-1, directly or from a closure that the loop helper each runs (ctxClosureEdge), and makes the extra
// calls of -calls (ctxExtraCalls) with n-N, directly (so n is signed). Unlike Go and Dart, the closure cannot capture the context
// while each holds it mutably, so each hands it back to the closure as its parameter. ctx.rs has, for each lane, the context struct,
// the helper, the reader of a set (sum; s_join, the sorted concatenation) and the driver, which holds every source and sink. A unit
// file imports what it calls from ctx.rs and the other unit files.
func rustCtxscc(o Options) (Program, error) {
	sh := ctxscc(o.Knobs)
	fields, closures, calls := o.knob("fields"), o.knob("closures"), o.knob("calls")
	lanes := rustLanes(o)
	writes := ctxWrites(o.N, fields)
	files := rustFiles(o.N, o.PerFile)
	var srcs []Source
	var mods []string
	for f := 0; f < files; f++ {
		first, end := f*o.PerFile, min(o.N, (f+1)*o.PerFile)
		var targets []int // the functions of other files that this file calls
		closure := false
		for i := first; i < end; i++ {
			closure = closure || ctxClosureEdge(o.N, closures, i)
			for _, to := range append([]int{(i + 1) % o.N}, ctxExtraCalls(o.N, calls, i)...) {
				if rustUnitFile(to, o.PerFile) != f {
					targets = append(targets, to)
				}
			}
		}
		slices.Sort(targets)
		targets = slices.Compact(targets)

		w := &Writer{Indent: "    "}
		var names []string
		for _, l := range lanes {
			names = append(names, l.Prefix+"Ctx")
			if closure {
				names = append(names, l.Prefix+"each")
			}
		}
		w.Line("use crate::ctx::{" + strings.Join(names, ", ") + "};")
		for k := 0; k < len(targets); {
			g := rustUnitFile(targets[k], o.PerFile)
			end := k
			for end < len(targets) && rustUnitFile(targets[end], o.PerFile) == g {
				end++
			}
			var fns []string
			for _, l := range lanes {
				for _, to := range targets[k:end] {
					fns = append(fns, fmt.Sprintf("%sf%d", l.Prefix, to))
				}
			}
			w.Line(fmt.Sprintf("use crate::%s::{%s};", rustMod(g), strings.Join(fns, ", ")))
			k = end
		}
		for _, l := range lanes {
			p := l.Prefix
			for i := first; i < end; i++ {
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %sf%d(c: &mut %sCtx, n: i64) {", p, i, p))
				w.Open()
				for _, wr := range writes[i] {
					w.Line(fmt.Sprintf("c.%s.extend(c.%s.iter().cloned());", ctxFieldName(fields, wr.To), ctxFieldName(fields, wr.From)))
				}
				w.Line("if n > 0 {")
				w.Open()
				next := (i + 1) % o.N
				if ctxClosureEdge(o.N, closures, i) {
					w.Line(fmt.Sprintf("%seach(c, 1, &mut |c| %sf%d(c, n - 1));", p, p, next))
				} else {
					w.Line(fmt.Sprintf("%sf%d(c, n - 1);", p, next))
				}
				for _, to := range ctxExtraCalls(o.N, calls, i) {
					w.Line(fmt.Sprintf("%sf%d(c, n - %d);", p, to, o.N))
				}
				w.Close()
				w.Line("}")
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{rustFile(f), w.Bytes()})
		mods = append(mods, rustMod(f))
	}

	ctx, srcPos, sinkPos := rustCtxFile(lanes, o.N, fields)
	sources, entries := map[string]int{}, map[string][]string{}
	var flows []Flow
	for _, l := range lanes {
		sources[l.Name] = sh.Sources(o.N)
		entries[l.Name] = []string{fmt.Sprintf("crate::ctx::%sdrive()", l.Prefix)}
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = l.Prefix + "drive"
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, ctx, rustRun(entries, sources))
	srcs = append(srcs, rustSupportMods(append(mods, "ctx"))...)
	nl := len(lanes)
	// The reader of a set and the driver are functions on top of those of the table.
	c := Counts{Functions: (sh.Functions(o.N) + 2) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustCtxFile is ctx.rs of n functions and f value fields, and the positions of the sources and the sinks
// of each lane, by id. The fields are named by ctxFieldName.
func rustCtxFile(lanes []Lane, n, f int) (Source, map[string]map[int]string, map[string]map[int]string) {
	const name = "ctx.rs"
	srcPos, sinkPos := map[string]map[int]string{}, map[string]map[int]string{}
	w := &Writer{Indent: "    "}
	w.Line("use std::collections::BTreeSet;")
	w.Line("")
	w.Line(rustUses(lanes))
	for _, l := range lanes {
		w.Line(fmt.Sprintf("use crate::%s::%sf0;", rustMod(0), l.Prefix)) // the driver calls function 0
	}
	for _, l := range lanes {
		p, set := l.Prefix, "BTreeSet<"+l.Type+">"
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
		block := func(head string, body func()) {
			w.Line("")
			w.Line(head + " {")
			w.Open()
			body()
			w.Close()
			w.Line("}")
		}
		w.Line("")
		w.Line("#[derive(Default)]")
		w.Line(fmt.Sprintf("pub struct %sCtx {", p))
		w.Open()
		for j := range f + 2 {
			w.Line(fmt.Sprintf("pub %s: %s,", ctxFieldName(f, j), set))
		}
		w.Close()
		w.Line("}")
		block(fmt.Sprintf("pub fn %seach(c: &mut %sCtx, times: usize, body: &mut dyn FnMut(&mut %sCtx))", p, p, p), func() {
			w.Line("for _ in 0..times {")
			w.Line("    body(&mut *c);")
			w.Line("}")
		})
		read, amp, lit := "sum", "", l.Lit
		if l.Name == "string" {
			read, amp, lit = p+"join", "&", l.Lit+".to_string()"
			block(fmt.Sprintf("fn %s(s: &%s) -> String", read, set), func() {
				w.Line("s.iter().map(String::as_str).collect()") // a BTreeSet iterates in order
			})
		} else {
			block(fmt.Sprintf("fn %s(s: &%s) -> i64", read, set), func() {
				w.Line("s.iter().sum()")
			})
		}
		block(fmt.Sprintf("pub fn %sdrive()", p), func() {
			w.Line(fmt.Sprintf("let mut c = %sCtx::default();", p))
			for j := range f + 1 {
				w.Tok(fmt.Sprintf("c.%s.insert(", ctxFieldName(f, j)))
				srcPos[l.Name][j] = w.Tok(l.Source + "(").At(name)
				w.Tok(fmt.Sprintf("%d));", j))
				w.End()
			}
			w.Line(fmt.Sprintf("c.w = BTreeSet::from([%s]);", lit))
			w.Line(fmt.Sprintf("for _ in 0..%d {", f))
			w.Line(fmt.Sprintf("    %sf0(&mut c, %d);", p, n))
			w.Line("}")
			for j := range f + 2 {
				sinkPos[l.Name][j] = w.Tok(l.Sink + "(").At(name)
				w.Tok(fmt.Sprintf("%d, %s%s(&c.%s));", j, amp, read, ctxFieldName(f, j)))
				w.End()
			}
		})
	}
	return Source{name, w.Bytes()}, srcPos, sinkPos
}
