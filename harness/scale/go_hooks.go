package scale

import (
	"fmt"
	"slices"
	"strings"
)

func init() {
	RegisterShape("go", "hooks", goHooks)
}

// goHooks renders hooks (see hooks for the order of the driver). The unit files have, for unit i and each lane, the type Obj<i> of its
// object and the factory hook<i>, which adds the closure that writes the deep field of that object. hub.go has the hub, its four
// methods and the driver. parts.go has the per-unit statements, in part functions of hookPart units: load (the sources), build (the
// objects and the factory calls) and check (the sinks). stir.go has the stirring calls, in part functions of -per-func calls. Each
// phase has a tree of functions above its parts, so the driver makes one call for it. The objects of a lane have different types, so
// they are kept as any, and check asserts the type back.
func goHooks(o Options) (Program, error) {
	sh, _ := ShapeByName("hooks")
	nest, places, perFunc := o.knob("nest"), o.knob("places"), o.knob("per-func")
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	n := o.N
	var srcs []Source
	for f := 0; f < goFiles(n, o.PerFile); f++ {
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i < n && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				obj := fmt.Sprintf("%sObj%d", l.Prefix, i)
				w.Line("")
				w.Line(fmt.Sprintf("type %s struct {", obj))
				w.Open()
				w.Line("next       *" + obj)
				w.Line("val, spare " + l.Type)
				w.Close()
				w.Line("}")
				w.Line("")
				w.Line(fmt.Sprintf("func %shook%d(h *%sHub, o *%s) {", l.Prefix, i, l.Prefix, obj))
				w.Open()
				w.Line(fmt.Sprintf("h.add(func(x %s) { o.%sval = x })", l.Type, goHookPath(nest)))
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{goUnitFile(f), w.Bytes()})
	}

	hub, parts, stir := &Writer{Indent: "\t"}, &Writer{Indent: "\t"}, &Writer{Indent: "\t"}
	for _, w := range []*Writer{hub, parts, stir} {
		w.Line("package main")
	}
	calls := slices.Collect(slices.Chunk(hookStir(n, places), perFunc))
	units := goFiles(n, hookPart)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	funcs := 0                             // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		src, sink := map[int]string{}, map[int]string{}
		srcPos[l.Name], sinkPos[l.Name] = src, sink
		// source writes the source call of id between head and tail, as one line of the file.
		source := func(w *Writer, file, head string, id int, tail string) {
			w.Tok(head)
			src[id] = w.Tok(l.Source + "(").At(file)
			w.Tok(fmt.Sprintf("%d)%s", id, tail))
			w.End()
		}
		unitsOf := func(part int) []int { return ints(part*hookPart, min(n, (part+1)*hookPart)) }
		phase := func(w *Writer, name, params, args string, leaves int, body func(part int)) string {
			root, made := goHookPhase(w, p+name, params, args, leaves, body)
			funcs += made
			return root + "(" + args + ")"
		}

		load := phase(parts, "load", "vals []"+l.Type, "vals", units, func(part int) {
			for _, i := range unitsOf(part) {
				source(parts, "parts.go", fmt.Sprintf("vals[%d] = ", i), i, "")
			}
		})
		build := phase(parts, "build", "h *"+p+"Hub, objs []any", "h, objs", units, func(part int) {
			for _, i := range unitsOf(part) {
				obj := fmt.Sprintf("%sObj%d", p, i)
				lit := "&" + obj + "{}"
				for range nest {
					lit = "&" + obj + "{next: " + lit + "}"
				}
				parts.Line(fmt.Sprintf("o%d := %s", i, lit))
				parts.Line(fmt.Sprintf("objs[%d] = o%d", i, i))
				parts.Line(fmt.Sprintf("%shook%d(h, o%d)", p, i, i))
			}
		})
		stirring := phase(stir, "stir", "h *"+p+"Hub, x "+l.Type, "h, x", len(calls), func(part int) {
			for _, c := range calls[part] {
				switch c.Op {
				case hookSwap:
					stir.Line(fmt.Sprintf("h.swap(%d, %d)", c.A, c.B))
				case hookFire:
					stir.Line(fmt.Sprintf("h.fire(%d, x)", c.A))
				case hookAll:
					stir.Line("h.all(x)")
				}
			}
		})
		check := phase(parts, "check", "objs []any", "objs", units, func(part int) {
			for _, i := range unitsOf(part) {
				parts.Line(fmt.Sprintf("o%d := objs[%d].(*%sObj%d)", i, i, p, i))
				for _, s := range []struct {
					id    int
					field string
				}{{i, "val"}, {n + i, "spare"}} {
					sink[s.id] = parts.Tok(l.Sink + "(").At("parts.go")
					parts.Tok(fmt.Sprintf("%d, o%d.%s%s)", s.id, i, goHookPath(nest), s.field))
					parts.End()
				}
			}
		})

		block := func(head string, body ...string) {
			hub.Line("")
			hub.Line(head + " {")
			hub.Open()
			for _, b := range body {
				hub.Line(b)
			}
			hub.Close()
			hub.Line("}")
		}
		method := "func (h *" + p + "Hub) "
		hub.Line("")
		hub.Line(fmt.Sprintf("type %sHub struct{ fs []func(%s) }", p, l.Type))
		block(fmt.Sprintf("%sadd(f func(%s))", method, l.Type), "h.fs = append(h.fs, f)")
		block(fmt.Sprintf("%sfire(i int, x %s)", method, l.Type), "h.fs[i](x)")
		block(method+"swap(a, b int)", "h.fs[a], h.fs[b] = h.fs[b], h.fs[a]")
		block(fmt.Sprintf("%sall(x %s)", method, l.Type), "for _, f := range h.fs {", "\tf(x)", "}")

		hub.Line("")
		hub.Line(fmt.Sprintf("func %sdrive() {", p))
		hub.Open()
		hub.Line("h := &" + p + "Hub{}")
		hub.Line(fmt.Sprintf("vals, objs := make([]%s, %d), make([]any, %d)", l.Type, n, n))
		hub.Line(load)
		hub.Line(build)
		source(hub, "hub.go", "x := ", n+1, "")
		hub.Line(stirring)
		for _, line := range []string{
			fmt.Sprintf("for m := 0; 3*m+1 < %d; m += 2 {", n),
			"\th.swap(3*m, 3*m+1)",
			"}",
			fmt.Sprintf("for i := 2; i < %d; i += 3 {", n),
			"\th.fire(i, vals[i])",
			"}",
		} {
			hub.Line(line)
		}
		source(hub, "hub.go", "h.all(", n, ")")
		for _, line := range []string{
			fmt.Sprintf("for i := 0; i < %d; i++ {", n),
			"\tif i%3 != 2 {",
			"\t\th.fire(i, vals[i])",
			"\t}",
			"}",
		} {
			hub.Line(line)
		}
		hub.Line(check)
		hub.Close()
		hub.Line("}")
		funcs++ // the driver
	}

	run := goRun(lanes, sh.Sources(n), nil, func(l Lane) []string { return []string{l.Prefix + "drive()"} })
	srcs = append(srcs, Source{"hub.go", hub.Bytes()}, Source{"parts.go", parts.Bytes()}, Source{"stir.go", stir.Bytes()},
		Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = fmt.Sprintf("%scheck%d", l.Prefix, (r.SinkID%n)/hookPart)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// goHookPath is the way from an object to the level of its written field, nest levels down.
func goHookPath(nest int) string { return strings.Repeat("next.", nest) }

// goHookPhase writes the part functions <name>0, <name>1, ... of one phase, body(k) writing the statements of part k, and above them
// functions <name>_<level>_<k> of at most hookPart calls each, until one is left. It returns that root and how many functions it wrote.
func goHookPhase(w *Writer, name, params, args string, parts int, body func(part int)) (root string, made int) {
	function := func(fn string, statements func()) {
		w.Line("")
		w.Line(fmt.Sprintf("func %s(%s) {", fn, params))
		w.Open()
		statements()
		w.Close()
		w.Line("}")
		made++
	}
	var names []string
	for k := range parts {
		names = append(names, fmt.Sprintf("%s%d", name, k))
		function(names[k], func() { body(k) })
	}
	for level := 1; len(names) > 1; level++ {
		var above []string
		for group := range slices.Chunk(names, hookPart) {
			fn := fmt.Sprintf("%s_%d_%d", name, level, len(above))
			above = append(above, fn)
			function(fn, func() {
				for _, callee := range group {
					w.Line(callee + "(" + args + ")")
				}
			})
		}
		names = above
	}
	return names[0], made
}
