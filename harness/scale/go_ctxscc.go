package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("go", "ctxscc", goCtxscc)
}

// goCtxscc renders ctxscc. In the unit files, function f<i> (string lane s_f<i>) makes its writes (ctxWrites) with maps.Copy, then,
// while n > 0, calls f<i+1> with n-1, directly or from a closure over the context that the loop helper each runs (ctxClosureEdge), and
// makes the extra calls of -calls (ctxExtraCalls) with n-N, directly. ctx.go has, for each lane, the context type, its constructor,
// the helper, the reader of a set (sum; s_join, the sorted concatenation) and the driver, which holds every source and sink.
func goCtxscc(o Options) (Program, error) {
	sh := ctxscc(o.Knobs)
	fields, closures, calls := o.knob("fields"), o.knob("closures"), o.knob("calls")
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	writes := ctxWrites(o.N, fields)
	var srcs []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		w.Line("")
		w.Line(`import "maps"`)
		for _, l := range lanes {
			p := l.Prefix
			for i := f * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == f; i++ {
				w.Line("")
				w.Line(fmt.Sprintf("func %sf%d(c *%sCtx, n int) {", p, i, p))
				w.Open()
				for _, wr := range writes[i] {
					w.Line(fmt.Sprintf("maps.Copy(c.%s, c.%s)", goCtxField(fields, wr.To), goCtxField(fields, wr.From)))
				}
				w.Line("if n > 0 {")
				w.Open()
				next := fmt.Sprintf("%sf%d(c, n-1)", p, (i+1)%o.N)
				if ctxClosureEdge(o.N, closures, i) {
					next = fmt.Sprintf("%seach(1, func(int) { %s })", p, next)
				}
				w.Line(next)
				for _, to := range ctxExtraCalls(o.N, calls, i) {
					w.Line(fmt.Sprintf("%sf%d(c, n-%d)", p, to, o.N))
				}
				w.Close()
				w.Line("}")
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{goUnitFile(f), w.Bytes()})
	}

	ctx, srcPos, sinkPos := goCtxFile(lanes, o.N, fields)
	run := goRun(lanes, sh.Sources(o.N), nil, func(l Lane) []string { return []string{l.Prefix + "drive()"} })
	srcs = append(srcs, ctx, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = l.Prefix + "drive"
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	// The constructor, the reader of a set and the driver are functions on top of those of the table.
	c := Counts{Functions: (sh.Functions(o.N) + 3) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// goCtxField is the name of the field with id j of a context with f value fields: a0..a(f-1), then w and spare.
func goCtxField(f, j int) string {
	switch j {
	case f:
		return "w"
	case f + 1:
		return "spare"
	}
	return fmt.Sprintf("a%d", j)
}

// goCtxFile is ctx.go of n functions and f value fields, and the positions of the sources and the sinks of each lane, by id.
func goCtxFile(lanes []Lane, n, f int) (Source, map[string]map[int]string, map[string]map[int]string) {
	const name = "ctx.go"
	srcPos, sinkPos := map[string]map[int]string{}, map[string]map[int]string{}
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	for _, l := range lanes {
		if l.Name == "string" {
			w.Line("")
			w.Line("import (")
			w.Line("\t\"maps\"")
			w.Line("\t\"slices\"")
			w.Line("\t\"strings\"")
			w.Line(")")
		}
	}
	// The key of a literal and the type of a field are padded to the longest name, spare, as gofmt aligns them.
	pad := func(s string) string { return s + strings.Repeat(" ", len("spare")-len(strings.TrimSuffix(s, ":"))) }
	for _, l := range lanes {
		p, set := l.Prefix, "map["+l.Type+"]bool"
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
		block := func(head string, body func()) {
			w.Line("")
			w.Line(head + " {")
			w.Open()
			body()
			w.Close()
			w.Line("}")
		}
		block(fmt.Sprintf("type %sCtx struct", p), func() {
			for j := range f + 2 {
				w.Line(pad(goCtxField(f, j)) + " " + set)
			}
		})
		block(fmt.Sprintf("func %snewCtx() *%sCtx", p, p), func() {
			w.Line(fmt.Sprintf("return &%sCtx{", p))
			w.Open()
			for j := range f + 2 {
				w.Line(pad(goCtxField(f, j)+":") + " " + set + "{},")
			}
			w.Close()
			w.Line("}")
		})
		block(fmt.Sprintf("func %seach(times int, body func(int))", p), func() {
			w.Line("for i := 0; i < times; i++ {")
			w.Line("\tbody(i)")
			w.Line("}")
		})
		read := "sum"
		if l.Name == "string" {
			read = p + "join"
			block(fmt.Sprintf("func %s(s %s) string", read, set), func() {
				w.Line(`return strings.Join(slices.Sorted(maps.Keys(s)), "")`)
			})
		} else {
			block(fmt.Sprintf("func %s(s %s) int", read, set), func() {
				w.Line("t := 0")
				w.Line("for v := range s {")
				w.Line("\tt += v")
				w.Line("}")
				w.Line("return t")
			})
		}
		block(fmt.Sprintf("func %sdrive()", p), func() {
			w.Line(fmt.Sprintf("c := %snewCtx()", p))
			for j := range f + 1 {
				w.Tok(fmt.Sprintf("c.%s[", goCtxField(f, j)))
				srcPos[l.Name][j] = w.Tok(l.Source + "(").At(name)
				w.Tok(fmt.Sprintf("%d)] = true", j))
				w.End()
			}
			w.Line(fmt.Sprintf("c.w = %s{%s: true}", set, l.Lit))
			w.Line(fmt.Sprintf("for r := 0; r < %d; r++ {", f))
			w.Line(fmt.Sprintf("\t%sf0(c, %d)", p, n))
			w.Line("}")
			for j := range f + 2 {
				sinkPos[l.Name][j] = w.Tok(l.Sink + "(").At(name)
				w.Tok(fmt.Sprintf("%d, %s(c.%s))", j, read, goCtxField(f, j)))
				w.End()
			}
		})
	}
	return Source{name, w.Bytes()}, srcPos, sinkPos
}
