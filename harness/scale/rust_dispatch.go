package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("rust", "dispatch", renderRustDispatch) }

// renderRustDispatch is the shape `dispatch` (PLAN §1.7): one trait with one method, N impls each with its own constant field, N
// units that take implementation i as `&dyn` of the trait and call it with source i. Its meaning table: source i reaches sink i
// through `apply` of implementation i only; the control of sink i is source (i+1) mod N. The trait is in u0000.rs, the other
// files `use` it. The string lane's types start with S_.
func renderRustDispatch(o Options) (Program, error) {
	lanes := rustLanes(o)
	ps := rustParts(o.N, o.PerFile, o.Pkgs)
	split := o.Pkgs > 1 // the trait is the module api, and every unit file uses it
	traitMod := ps[0].Mod
	if split {
		traitMod = "crate::api"
	}
	type pos struct{ src, sink Pos }
	where := map[string][]pos{}
	fileOf := func(i int) string { return ps[rustPartOf(ps, i)].Name }
	var srcs []Source
	calls := map[string][]string{}
	sources := map[string]int{}
	for f, part := range ps {
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		if split || f > 0 {
			var ts []string
			for _, l := range lanes {
				ts = append(ts, strings.ToUpper(l.Prefix)+"Op")
			}
			w.Line(fmt.Sprintf("use %s::{%s};", traitMod, strings.Join(ts, ", ")))
		}
		for _, l := range lanes {
			p := strings.ToUpper(l.Prefix)
			if f == 0 && !split {
				rustTrait(w, p, l)
			}
			for i := part.Lo; i < part.Hi; i++ {
				c := fmt.Sprint(10 + i)
				amp := ""
				if l.Name == "string" {
					c = fmt.Sprintf("%q.to_string()", c)
					amp = "&"
				}
				w.Line("")
				w.Line(fmt.Sprintf("pub struct %sA%d { pub c: %s }", p, i, l.Type))
				w.Line("")
				w.Line(fmt.Sprintf("impl %sOp for %sA%d {", p, p, i))
				w.Open()
				w.Line(fmt.Sprintf("fn apply(&self, x: %s) -> %s { %s }", l.Type, l.Type, l.Step("x", "self.c")))
				w.Close()
				w.Line("}")
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su%d() {", l.Prefix, i))
				w.Open()
				w.Line(fmt.Sprintf("let o: &dyn %sOp = &%sA%d { c: %s };", p, p, i, c))
				sink := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %so.apply(", i, amp))
				src := w.Tok(l.Source + "(")
				w.Tok(fmt.Sprintf("%d)));", i))
				w.End()
				w.Close()
				w.Line("}")
				where[l.Name] = append(where[l.Name], pos{src, sink})
				calls[l.Name] = append(calls[l.Name], fmt.Sprintf("%s::%su%d()", part.Mod, l.Prefix, i))
			}
		}
		srcs = append(srcs, Source{part.Name, w.Bytes()})
	}
	var flows []Flow
	for _, l := range lanes {
		sources[l.Name] = o.N
		for j := 0; j < o.N; j++ {
			for _, k := range []int{j, (j + 1) % o.N} {
				flows = append(flows, Flow{Flow: k == j, Func: fmt.Sprintf("%su%d", l.Prefix, j), ID: fmt.Sprintf("%s-%d-%d", l.Name, k, j),
					Sink: where[l.Name][j].sink.At(fileOf(j)), Source: where[l.Name][k].src.At(fileOf(k)), Type: l.Name, SrcID: k, SinkID: j})
			}
		}
	}
	if split {
		w := &Writer{Indent: "    "}
		for _, l := range lanes {
			rustTrait(w, strings.ToUpper(l.Prefix), l)
		}
		srcs = append(srcs, Source{"api.rs", w.Bytes()})
		srcs = append(srcs, rustSupportParts(ps, "api")...)
	} else {
		srcs = append(srcs, rustSupportParts(ps)...)
	}
	srcs = append(srcs, rustRun(calls, sources))
	n := len(lanes)
	return Program{Sources: srcs, Flows: flows,
		Meta: Meta{Counts: Counts{Functions: o.N * n, Types: (o.N + 1) * n, Sources: o.N * n, Sinks: o.N * n}}}, nil
}

// rustTrait writes the trait of one lane (p is the prefix of its name).
func rustTrait(w *Writer, p string, l Lane) {
	w.Line("")
	w.Line(fmt.Sprintf("pub trait %sOp {", p))
	w.Open()
	w.Line(fmt.Sprintf("fn apply(&self, x: %s) -> %s;", l.Type, l.Type))
	w.Close()
	w.Line("}")
}
