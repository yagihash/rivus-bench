package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("rust", "nest", renderRustNest) }

// renderRustNest is the shape `nest` (PLAN §1.6): types T0..TN, level i holds source i in `v` and Box<T(i-1)> in `inner`; `build`
// makes the whole object from the inside out, `read` goes down one level at a time and sinks level j's v with sink j. The types are
// spread over the unit files (N+1 units); build and read are in the last file. The string lane's names start with S (ST3, s_build).
func renderRustNest(o Options) (Program, error) {
	if o.N > RustNestMaxN {
		return Program{}, fmt.Errorf("rust nest: N = %d is above the cap %d (rustc overflows its stack on the debuginfo of a deeper chain)", o.N, RustNestMaxN)
	}
	lanes := rustLanes(o)
	units := o.N + 1
	files := rustFiles(units, o.PerFile)
	last := files - 1
	shape, _ := ShapeByName("nest")
	type at struct{ src, sink Pos }
	where := map[string][]at{}
	calls := map[string][]string{}
	sources := map[string]int{}
	tname := func(l Lane, i int) string {
		return fmt.Sprintf("%sT%d", strings.ToUpper(strings.TrimSuffix(l.Prefix, "_")), i)
	}
	tpath := func(l Lane, i int) string {
		return fmt.Sprintf("crate::%s::%s", rustMod(rustUnitFile(i, o.PerFile)), tname(l, i))
	}
	var srcs []Source
	for f := 0; f < files; f++ {
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		for i := f * o.PerFile; i < units && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("pub struct %s {", tname(l, i)))
				w.Open()
				if i > 0 {
					w.Line(fmt.Sprintf("pub inner: Box<%s>,", tpath(l, i-1)))
				}
				w.Line(fmt.Sprintf("pub v: %s,", l.Type))
				w.Close()
				w.Line("}")
			}
		}
		if f == last {
			for _, l := range lanes {
				top := tpath(l, o.N)
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %sbuild() -> %s {", l.Prefix, top))
				w.Open()
				ps := make([]Pos, units)
				for i := 0; i < units; i++ {
					if i == 0 {
						w.Tok(fmt.Sprintf("let t0 = %s { v: ", tpath(l, 0)))
					} else {
						w.Tok(fmt.Sprintf("let t%d = %s { inner: Box::new(t%d), v: ", i, tpath(l, i), i-1))
					}
					ps[i] = w.Tok(l.Source + "(")
					w.Tok(fmt.Sprintf("%d) };", i))
					w.End()
				}
				w.Line(fmt.Sprintf("t%d", o.N))
				w.Close()
				w.Line("}")
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %sread(t%d: &%s) {", l.Prefix, o.N, top))
				w.Open()
				ss := make([]Pos, units)
				for j := o.N; j >= 0; j-- {
					if j < o.N {
						w.Line(fmt.Sprintf("let t%d: &%s = &t%d.inner;", j, tpath(l, j), j+1))
					}
					ss[j] = w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, %st%d.v);", j, ampOf(l), j))
					w.End()
				}
				w.Close()
				w.Line("}")
				for i := range ps {
					where[l.Name] = append(where[l.Name], at{ps[i], ss[i]})
				}
				m := rustMod(last)
				calls[l.Name] = []string{fmt.Sprintf("crate::%s::%sread(&crate::%s::%sbuild())", m, l.Prefix, m, l.Prefix)}
				sources[l.Name] = units
			}
		}
		srcs = append(srcs, Source{rustFile(f), w.Bytes()})
	}
	var flows []Flow
	for _, l := range lanes {
		for _, r := range shape.Rows(o.N, l.Name) {
			r.Func = l.Prefix + "read"
			r.Sink = where[l.Name][r.SinkID].sink.At(rustFile(last))
			r.Source = where[l.Name][r.SrcID].src.At(rustFile(last))
			flows = append(flows, r)
		}
	}
	support := rustSupport(files)
	// drop check and auto traits walk the whole chain of Boxes: rustc's recursion limit (128) must be above N (measured, see PR)
	support[1].Text = append([]byte(fmt.Sprintf("#![recursion_limit = \"%d\"]\n", RustNestLimit(o.N))), support[1].Text...)
	srcs = append(srcs, support...)
	srcs = append(srcs, rustRun(calls, sources))
	n := len(lanes)
	return Program{Sources: srcs, Flows: flows,
		Meta: Meta{MaxN: RustNestMaxN, Counts: Counts{Functions: 2 * n, Types: units * n, Sources: units * n, Sinks: units * n}}}, nil
}

// ampOf is the borrow of a sink argument: the string lane's sink takes a &str.
func ampOf(l Lane) string {
	if l.Name == "string" {
		return "&"
	}
	return ""
}

// RustNestLimit is the recursion_limit of a nest program of size N.
func RustNestLimit(n int) int { return n + 128 }

// RustNestMaxN is the largest N of a Rust nest (measured with rustc 1.100.0 and the flags of take-truth and check-scale, which have
// debuginfo=1): N = 2750 builds and runs, N = 3000 makes rustc die with a stack overflow. Without debuginfo N = 10000 builds.
const RustNestMaxN = 2500
