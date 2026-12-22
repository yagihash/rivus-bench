package scale

import (
	"fmt"
	"slices"
	"strings"
)

func init() {
	RegisterShape("dart", "hooks", dartHooks)
}

// dartHooks renders hooks (see hooks for the order of the driver), as goHooks does. The unit files have, for unit i and each lane, the
// class Obj<i> of its object and the factory hook<i>, which adds the closure that writes the deep field of that object. hub.dart has the
// hub, its four methods and the driver. parts.dart has the per-unit statements, in part functions of hookPart units: load (the sources),
// build (the objects and the factory calls) and check (the sinks). stir.dart has the stirring calls, in part functions of -per-func
// calls. Each phase has a tree of functions above its parts, so the driver makes one call for it. next is late, not nullable, so the way
// to the written field has no null check. The objects of a lane have different types, so they are kept as Object?, and check casts back.
func dartHooks(o Options) (Program, error) {
	sh, _ := ShapeByName("hooks")
	nest, places, perFunc := o.knob("nest"), o.knob("places"), o.knob("per-func")
	lanes := dartLanes(o)
	n := o.N
	files := dartSplit(n, o.PerFile)
	var srcs []Source
	var unitPaths []string
	for f := 0; f < files; f++ {
		name := dartUnitFile(f)
		unitPaths = append(unitPaths, name)
		w := &Writer{Indent: "  "}
		w.Line("import 'hub.dart';")
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				obj := fmt.Sprintf("%sObj%d", l.Prefix, i)
				w.Line("")
				w.Line(fmt.Sprintf("class %s {", obj))
				w.Open()
				w.Line(fmt.Sprintf("late %s next;", obj))
				w.Line(fmt.Sprintf("%s val = %s;", l.Type, l.Zero))
				w.Line(fmt.Sprintf("%s spare = %s;", l.Type, l.Zero))
				w.Close()
				w.Line("}")
				w.Line("")
				w.Line(fmt.Sprintf("void %shook%d(%sHub h, %s o) {", l.Prefix, i, l.Prefix, obj))
				w.Open()
				w.Line(fmt.Sprintf("h.add((%s x) {", l.Type))
				w.Line(fmt.Sprintf("  o.%sval = x;", dartHookPath(nest)))
				w.Line("});")
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	hub, parts, stir := &Writer{Indent: "  "}, &Writer{Indent: "  "}, &Writer{Indent: "  "}
	imports := func(w *Writer, paths ...string) {
		for _, p := range paths {
			w.Line(fmt.Sprintf("import '%s';", p))
		}
	}
	imports(hub, "bench.dart", "parts.dart", "stir.dart")
	imports(parts, append([]string{"bench.dart", "hub.dart"}, unitPaths...)...)
	imports(stir, "hub.dart")
	calls := slices.Collect(slices.Chunk(hookStir(n, places), perFunc))
	units := dartSplit(n, hookPart)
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
			root, made := dartHookPhase(w, p+name, params, args, leaves, body)
			funcs += made
			return root + "(" + args + ");"
		}

		load := phase(parts, "load", "List<"+l.Type+"> vals", "vals", units, func(part int) {
			for _, i := range unitsOf(part) {
				source(parts, "parts.dart", fmt.Sprintf("vals[%d] = ", i), i, ";")
			}
		})
		build := phase(parts, "build", p+"Hub h, List<Object?> objs", "h, objs", units, func(part int) {
			for _, i := range unitsOf(part) {
				obj := fmt.Sprintf("%sObj%d", p, i)
				lit := obj + "()"
				for d := range nest {
					if d > 0 {
						lit = "(" + lit + ")"
					}
					lit = obj + "()..next = " + lit
				}
				parts.Line(fmt.Sprintf("final o%d = %s;", i, lit))
				parts.Line(fmt.Sprintf("objs[%d] = o%d;", i, i))
				parts.Line(fmt.Sprintf("%shook%d(h, o%d);", p, i, i))
			}
		})
		stirring := phase(stir, "stir", p+"Hub h, "+l.Type+" x", "h, x", len(calls), func(part int) {
			for _, c := range calls[part] {
				switch c.Op {
				case hookSwap:
					stir.Line(fmt.Sprintf("h.swap(%d, %d);", c.A, c.B))
				case hookFire:
					stir.Line(fmt.Sprintf("h.fire(%d, x);", c.A))
				case hookAll:
					stir.Line("h.all(x);")
				}
			}
		})
		check := phase(parts, "check", "List<Object?> objs", "objs", units, func(part int) {
			for _, i := range unitsOf(part) {
				parts.Line(fmt.Sprintf("final o%d = objs[%d] as %sObj%d;", i, i, p, i))
				for _, s := range []struct {
					id    int
					field string
				}{{i, "val"}, {n + i, "spare"}} {
					sink[s.id] = parts.Tok(l.Sink + "(").At("parts.dart")
					parts.Tok(fmt.Sprintf("%d, o%d.%s%s);", s.id, i, dartHookPath(nest), s.field))
					parts.End()
				}
			}
		})

		method := func(head string, body ...string) {
			hub.Line("")
			hub.Line(head + " {")
			hub.Open()
			for _, b := range body {
				hub.Line(b)
			}
			hub.Close()
			hub.Line("}")
		}
		fn := fmt.Sprintf("void Function(%s)", l.Type)
		hub.Line("")
		hub.Line("class " + p + "Hub {")
		hub.Open()
		hub.Line(fmt.Sprintf("final List<%s> fs = [];", fn))
		method("void add("+fn+" f)", "fs.add(f);")
		method("void fire(int i, "+l.Type+" x)", "fs[i](x);")
		method("void swap(int a, int b)", "final f = fs[a];", "fs[a] = fs[b];", "fs[b] = f;")
		method("void all("+l.Type+" x)", "for (final f in fs) {", "  f(x);", "}")
		hub.Close()
		hub.Line("}")

		hub.Line("")
		hub.Line(fmt.Sprintf("void %sdrive() {", p))
		hub.Open()
		hub.Line("final h = " + p + "Hub();")
		hub.Line(fmt.Sprintf("final vals = List<%s>.filled(%d, %s);", l.Type, n, l.Zero))
		hub.Line(fmt.Sprintf("final objs = List<Object?>.filled(%d, null);", n))
		hub.Line(load)
		hub.Line(build)
		source(hub, "hub.dart", "final x = ", n+1, ";")
		hub.Line(stirring)
		for _, line := range []string{
			fmt.Sprintf("for (var m = 0; 3 * m + 1 < %d; m += 2) {", n),
			"  h.swap(3 * m, 3 * m + 1);",
			"}",
			fmt.Sprintf("for (var i = 2; i < %d; i += 3) {", n),
			"  h.fire(i, vals[i]);",
			"}",
		} {
			hub.Line(line)
		}
		source(hub, "hub.dart", "h.all(", n, ");")
		for _, line := range []string{
			fmt.Sprintf("for (var i = 0; i < %d; i++) {", n),
			"  if (i % 3 != 2) {",
			"    h.fire(i, vals[i]);",
			"  }",
			"}",
		} {
			hub.Line(line)
		}
		hub.Line(check)
		hub.Close()
		hub.Line("}")
		funcs++ // the driver
	}

	run := dartRunPaths([]string{"hub.dart"}, lanes, sh.Sources(n), func(l Lane) []string { return []string{l.Prefix + "drive();"} })
	srcs = append(srcs, Source{"hub.dart", hub.Bytes()}, Source{"parts.dart", parts.Bytes()}, Source{"stir.dart", stir.Bytes()},
		Source{"bench.dart", []byte(dartBench)}, run)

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

// dartHookPath is the way from an object to the level of its written field, nest levels down.
func dartHookPath(nest int) string { return strings.Repeat("next.", nest) }

// dartHookPhase is goHookPhase in Dart: the part functions <name>0, <name>1, ... of one phase and above them functions
// <name>_<level>_<k> of at most hookPart calls each, until one is left. It returns that root and how many functions it wrote.
func dartHookPhase(w *Writer, name, params, args string, parts int, body func(part int)) (root string, made int) {
	function := func(fn string, statements func()) {
		w.Line("")
		w.Line(fmt.Sprintf("void %s(%s) {", fn, params))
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
					w.Line(callee + "(" + args + ");")
				}
			})
		}
		names = above
	}
	return names[0], made
}
