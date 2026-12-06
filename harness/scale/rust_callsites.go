package scale

import "fmt"

func init() { RegisterShape("rust", "callsites", renderRustCallsites) }

// renderRustCallsites is the shape `callsites` (PLAN §1.5): one helper, N functions that each call it with their own source and sink
// the result. Its meaning table: source i reaches sink i only; the control of sink i is source (i+1) mod N. No condition, so nothing
// is implicit. The helper is written first in u0000.rs; every unit is `pub fn <prefix>u<i>()`.
func renderRustCallsites(o Options) (Program, error) {
	lanes := rustLanes(o)
	files := rustFiles(o.N, o.PerFile)
	type pos struct{ src, sink Pos }
	where := map[string][]pos{} // lane -> unit -> positions
	fileOf := func(i int) string { return rustFile(rustUnitFile(i, o.PerFile)) }
	var srcs []Source
	calls := map[string][]string{}
	sources := map[string]int{}
	for f := 0; f < files; f++ {
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		for _, l := range lanes {
			if f == 0 {
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %sid(x: %s) -> %s { x }", l.Prefix, l.Type, l.Type))
			}
		}
		for i := f * o.PerFile; i < o.N && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su%d() {", l.Prefix, i))
				w.Open()
				amp := ""
				if l.Name == "string" {
					amp = "&"
				}
				sink := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, %scrate::%s::%sid(", i, amp, rustMod(0), l.Prefix))
				src := w.Tok(l.Source + "(")
				w.Tok(fmt.Sprintf("%d)));", i))
				w.End()
				w.Close()
				w.Line("}")
				where[l.Name] = append(where[l.Name], pos{src, sink})
				calls[l.Name] = append(calls[l.Name], fmt.Sprintf("crate::%s::%su%d()", rustMod(f), l.Prefix, i))
			}
		}
		srcs = append(srcs, Source{rustFile(f), w.Bytes()})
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
	srcs = append(srcs, rustSupport(files)...)
	srcs = append(srcs, rustRun(calls, sources))
	n := len(lanes)
	return Program{Sources: srcs, Flows: flows,
		Meta: Meta{Counts: Counts{Functions: (o.N + 1) * n, Sources: o.N * n, Sinks: o.N * n}}}, nil
}
