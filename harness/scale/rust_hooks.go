package scale

import (
	"fmt"
	"slices"
	"strings"
)

func init() {
	RegisterShape("rust", "hooks", rustHooks)
}

// rustHooks renders hooks (see hooks for the order of the driver), as goHooks does. The unit files have, for unit i and each lane, the
// struct Obj<i> of its object and the factory hook<i>, which adds the closure that writes the deep field of
// that object. hub.rs has the hub, its four methods and the driver. parts.rs has the per-unit statements, in part functions of
// hookPart units: load (the sources), build (the objects and the factory calls) and check (the sinks). stir.rs has the stirring calls,
// in part functions of -per-func calls. Each phase has a tree of functions above its parts, so the driver makes one call for it.
//
// The closure and the driver share an object, so it is in an Rc and its written fields are cells: Cell in the int lane, RefCell in the
// string lane, whose value is cloned to be passed on. No object refers to a closure, so there is no cycle. A next is an Option<Box>,
// since a struct cannot hold itself. build makes one level per line, but the way to the written field (rustHookPath) is one method
// chain, which -nest makes longer. The objects of a lane have different types, so the driver keeps them as Rc<dyn Any>, and check
// casts back.
func rustHooks(o Options) (Program, error) {
	sh, _ := ShapeByName("hooks")
	nest, places, perFunc := o.knob("nest"), o.knob("places"), o.knob("per-func")
	lanes := rustLanes(o)
	n := o.N
	files := rustFiles(n, o.PerFile)
	var srcs []Source
	var mods []string
	for f := 0; f < files; f++ {
		name := rustFile(f)
		mods = append(mods, rustMod(f))
		w := &Writer{Indent: "    "}
		cells := []string{}
		for _, l := range lanes {
			cells = append(cells, rustHookCell(l))
		}
		slices.Sort(cells)
		w.Line("use std::" + rustUseList("cell", cells) + ";")
		w.Line("use std::rc::Rc;")
		var hubs []string
		for _, l := range lanes {
			hubs = append(hubs, rustHookHub(l))
		}
		w.Line("use crate::" + rustUseList("hub", hubs) + ";")
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				obj := rustHookObj(l, i)
				cell := rustHookCell(l)
				w.Line("")
				w.Line(fmt.Sprintf("pub struct %s {", obj))
				w.Open()
				w.Line(fmt.Sprintf("pub next: Option<Box<%s>>,", obj))
				w.Line(fmt.Sprintf("pub val: %s<%s>,", cell, l.Type))
				w.Line(fmt.Sprintf("pub spare: %s<%s>,", cell, l.Type))
				w.Close()
				w.Line("}")
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %shook%d(h: &%s, o: Rc<%s>) {", l.Prefix, i, rustHookHub(l), obj))
				w.Open()
				write := fmt.Sprintf("o.%sval.set(x)", rustHookPath(nest))
				if l.Name == "string" {
					write = fmt.Sprintf("*o.%sval.borrow_mut() = x", rustHookPath(nest))
				}
				w.Line(fmt.Sprintf("h.add(Rc::new(move |x: %s| %s));", l.Type, write))
				w.Close()
				w.Line("}")
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	hub, parts, stir := &Writer{Indent: "    "}, &Writer{Indent: "    "}, &Writer{Indent: "    "}
	var hubs, sources, sinks []string
	for _, l := range lanes {
		hubs, sources, sinks = append(hubs, rustHookHub(l)), append(sources, l.Source), append(sinks, l.Sink)
	}
	hub.Line("use std::any::Any;")
	hub.Line("use std::cell::RefCell;")
	hub.Line("use std::rc::Rc;")
	hub.Line("use crate::" + rustUseList("bench", sources) + ";")
	var cells []string
	for _, l := range lanes {
		cells = append(cells, rustHookCell(l))
	}
	slices.Sort(cells)
	parts.Line("use std::any::Any;")
	parts.Line("use std::" + rustUseList("cell", cells) + ";")
	parts.Line("use std::rc::Rc;")
	parts.Line("use crate::" + rustUseList("bench", append(slices.Clone(sinks), sources...)) + ";")
	parts.Line("use crate::" + rustUseList("hub", hubs) + ";")
	for _, m := range mods {
		parts.Line("use crate::" + m + "::*;")
	}
	stir.Line("use crate::" + rustUseList("hub", hubs) + ";")

	calls := slices.Collect(slices.Chunk(hookStir(n, places), perFunc))
	units := rustFiles(n, hookPart)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	funcs := 0                             // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		src, sink := map[int]string{}, map[int]string{}
		srcPos[l.Name], sinkPos[l.Name] = src, sink
		isString := l.Name == "string"
		// source writes the source call of id between head and tail, as one line of the file.
		source := func(w *Writer, file, head string, id int, tail string) {
			w.Tok(head)
			src[id] = w.Tok(l.Source + "(").At(file)
			w.Tok(fmt.Sprintf("%d)%s", id, tail))
			w.End()
		}
		unitsOf := func(part int) []int { return ints(part*hookPart, min(n, (part+1)*hookPart)) }
		phase := func(w *Writer, name, params, args string, leaves int, body func(part int)) string {
			root, made := rustHookPhase(w, p+name, params, args, leaves, body)
			funcs += made
			return root
		}

		load := phase(parts, "load", "vals: &mut ["+l.Type+"]", "vals", units, func(part int) {
			for _, i := range unitsOf(part) {
				source(parts, "parts.rs", fmt.Sprintf("vals[%d] = ", i), i, ";")
			}
		})
		build := phase(parts, "build", "h: &"+rustHookHub(l)+", objs: &mut Vec<Rc<dyn Any>>", "h, objs", units, func(part int) {
			for _, i := range unitsOf(part) {
				obj, cell, zero := rustHookObj(l, i), rustHookCell(l), l.Zero
				if isString {
					zero = "String::new()"
				}
				fields := fmt.Sprintf("val: %s::new(%s), spare: %s::new(%s)", cell, zero, cell, zero)
				parts.Line(fmt.Sprintf("let o%d = %s { next: None, %s };", i, obj, fields))
				for range nest {
					parts.Line(fmt.Sprintf("let o%d = %s { next: Some(Box::new(o%d)), %s };", i, obj, i, fields))
				}
				parts.Line(fmt.Sprintf("let o%d = Rc::new(o%d);", i, i))
				parts.Line(fmt.Sprintf("objs.push(o%d.clone());", i))
				parts.Line(fmt.Sprintf("%shook%d(h, o%d);", p, i, i))
			}
		})
		// The value of the stirring phase is passed on to every call, so a String is cloned.
		x := "x"
		if isString {
			x = "x.clone()"
		}
		stirring := phase(stir, "stir", "h: &"+rustHookHub(l)+", x: "+rustHookRef(l), "h, x", len(calls), func(part int) {
			for _, c := range calls[part] {
				switch c.Op {
				case hookSwap:
					stir.Line(fmt.Sprintf("h.swap(%d, %d);", c.A, c.B))
				case hookFire:
					stir.Line(fmt.Sprintf("h.fire(%d, %s);", c.A, x))
				case hookAll:
					stir.Line(fmt.Sprintf("h.all(%s);", x))
				}
			}
		})
		check := phase(parts, "check", "objs: &[Rc<dyn Any>]", "objs", units, func(part int) {
			for _, i := range unitsOf(part) {
				parts.Line(fmt.Sprintf("let o%d = objs[%d].downcast_ref::<%s>().unwrap();", i, i, rustHookObj(l, i)))
				for _, s := range []struct {
					id    int
					field string
				}{{i, "val"}, {n + i, "spare"}} {
					read := fmt.Sprintf("o%d.%s%s.get()", i, rustHookPath(nest), s.field)
					if isString {
						read = fmt.Sprintf("&o%d.%s%s.borrow()", i, rustHookPath(nest), s.field)
					}
					sink[s.id] = parts.Tok(l.Sink + "(").At("parts.rs")
					parts.Tok(fmt.Sprintf("%d, %s);", s.id, read))
					parts.End()
				}
			}
		})

		method := func(head string, body ...string) {
			hub.Line(head + " {")
			hub.Open()
			for _, b := range body {
				hub.Line(b)
			}
			hub.Close()
			hub.Line("}")
		}
		t := rustHookHub(l)
		fn := fmt.Sprintf("Rc<dyn Fn(%s)>", l.Type)
		hub.Line("")
		hub.Line("pub struct " + t + " {")
		hub.Open()
		hub.Line(fmt.Sprintf("fs: RefCell<Vec<%s>>,", fn))
		hub.Close()
		hub.Line("}")
		hub.Line("")
		hub.Line("impl " + t + " {")
		hub.Open()
		method("pub fn add(&self, f: "+fn+")", "self.fs.borrow_mut().push(f);")
		hub.Line("")
		method("pub fn fire(&self, i: usize, x: "+l.Type+")", "(self.fs.borrow()[i])(x);")
		hub.Line("")
		method("pub fn swap(&self, a: usize, b: usize)", "self.fs.borrow_mut().swap(a, b);")
		hub.Line("")
		each := "x"
		if isString {
			each = "x.clone()"
		}
		method("pub fn all(&self, x: "+l.Type+")", "for f in self.fs.borrow().iter() {", "    f("+each+");", "}")
		hub.Close()
		hub.Line("}")

		val, zero := "vals[i]", l.Zero
		if isString {
			val, zero = "vals[i].clone()", "String::new()"
		}
		hub.Line("")
		hub.Line(fmt.Sprintf("pub fn %sdrive() {", p))
		hub.Open()
		hub.Line(fmt.Sprintf("let h = %s { fs: RefCell::new(Vec::new()) };", t))
		hub.Line(fmt.Sprintf("let mut vals: Vec<%s> = vec![%s; %d];", l.Type, zero, n))
		hub.Line(fmt.Sprintf("let mut objs: Vec<Rc<dyn Any>> = Vec::with_capacity(%d);", n))
		hub.Line("crate::parts::" + load + "(&mut vals);")
		hub.Line("crate::parts::" + build + "(&h, &mut objs);")
		source(hub, "hub.rs", "let x = ", n+1, ";")
		arg := "x"
		if isString {
			arg = "&x"
		}
		hub.Line("crate::stir::" + stirring + "(&h, " + arg + ");")
		for _, line := range []string{
			fmt.Sprintf("for m in (0..).step_by(2).take_while(|m| 3 * m + 1 < %d) {", n),
			"    h.swap(3 * m, 3 * m + 1);",
			"}",
			fmt.Sprintf("for i in (2..%d).step_by(3) {", n),
			"    h.fire(i, " + val + ");",
			"}",
		} {
			hub.Line(line)
		}
		source(hub, "hub.rs", "h.all(", n, ");")
		for _, line := range []string{
			fmt.Sprintf("for i in 0..%d {", n),
			"    if i % 3 != 2 {",
			"        h.fire(i, " + val + ");",
			"    }",
			"}",
		} {
			hub.Line(line)
		}
		hub.Line("crate::parts::" + check + "(&objs);")
		hub.Close()
		hub.Line("}")
		funcs++ // the driver
	}

	runCalls := map[string][]string{}
	counts := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		runCalls[l.Name] = []string{"crate::hub::" + l.Prefix + "drive()"}
		counts[l.Name] = sh.Sources(n)
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = fmt.Sprintf("%scheck%d", l.Prefix, (r.SinkID%n)/hookPart)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, Source{"hub.rs", hub.Bytes()}, Source{"parts.rs", parts.Bytes()}, Source{"stir.rs", stir.Bytes()},
		rustRun(runCalls, counts))
	srcs = append(srcs, rustSupportMods(append(mods, "hub", "parts", "stir"))...)
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustUseList is `mod::a` for one name and `mod::{a, b}` for more.
func rustUseList(mod string, names []string) string {
	names = slices.Compact(slices.Clone(names))
	if len(names) == 1 {
		return mod + "::" + names[0]
	}
	return mod + "::{" + strings.Join(names, ", ") + "}"
}

// rustHookCell is the cell of a written field: a String is not Copy, so the string lane has a RefCell.
func rustHookCell(l Lane) string {
	if l.Name == "string" {
		return "RefCell"
	}
	return "Cell"
}

// rustHookHub is the name of the hub type of a lane, and rustHookObj that of the object of unit i.
func rustHookHub(l Lane) string        { return strings.ToUpper(l.Prefix) + "Hub" }
func rustHookObj(l Lane, i int) string { return fmt.Sprintf("%sObj%d", strings.ToUpper(l.Prefix), i) }

// rustHookRef is how the stirring functions take the value they pass on.
func rustHookRef(l Lane) string {
	if l.Name == "string" {
		return "&String"
	}
	return l.Type
}

// rustHookPath is the way from an object to the level of its written field, nest levels down.
func rustHookPath(nest int) string { return strings.Repeat("next.as_ref().unwrap().", nest) }

// rustHookPhase is goHookPhase in Rust: the part functions <name>0, <name>1, ... of one phase and above them functions
// <name>_<level>_<k> of at most hookPart calls each, until one is left. args names the parameters, which every call passes on. It
// returns that root and how many functions it wrote.
func rustHookPhase(w *Writer, name, params, args string, parts int, body func(part int)) (root string, made int) {
	function := func(fn string, statements func()) {
		w.Line("")
		w.Line(fmt.Sprintf("pub fn %s(%s) {", fn, params))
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
