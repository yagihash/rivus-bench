package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("rust", "treewalk", rustTreewalk)
}

// rustTreewalk renders treewalk. For each lane there is the trait Part (string lane S_Part, in the first unit file) and, in the unit
// files, kind i as the struct K<i> with the references left and right (Rc) and parent (Weak), each None when the tree has no such
// part, its methods each, which passes each reference that is set to the callback, and walk, which holds the kind's source and sink,
// and link, which wires the references after the parts exist. The references are in a RefCell and done in a Cell only because of that
// wiring and because walk takes &self. A String is moved by a call, so the callback of the string lane passes a clone of the value.
// run.rs is the driver: it builds the N parts (the other fields are their defaults), links them and calls walk on part 0.
func rustTreewalk(o Options) (Program, error) {
	sh := treewalk()
	lanes := rustLanes(o)
	units := sh.Units(o.N)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}
	files := rustFiles(o.N, o.PerFile)
	var srcs []Source
	for f := 0; f < files; f++ {
		name := rustFile(f)
		w := &Writer{Indent: "    "}
		w.Line("use std::cell::{Cell, RefCell};")
		w.Line("use std::rc::{Rc, Weak};")
		w.Line(rustUses(lanes))
		if f > 0 {
			var ts []string
			for _, l := range lanes {
				ts = append(ts, rustTreePrefix(l)+"Part")
			}
			w.Line(fmt.Sprintf("use crate::%s::{%s};", rustMod(0), strings.Join(ts, ", ")))
		}
		for _, l := range lanes {
			if f == 0 {
				p := rustTreePrefix(l)
				w.Line("")
				w.Line(fmt.Sprintf("pub trait %sPart {", p))
				w.Open()
				w.Line(fmt.Sprintf("fn each(&self, f: &mut dyn FnMut(&dyn %sPart));", p))
				w.Line(fmt.Sprintf("fn walk(&self, x: %s) -> %s;", l.Type, l.Type))
				w.Close()
				w.Line("}")
			}
			for i := f * o.PerFile; i < o.N && rustUnitFile(i, o.PerFile) == f; i++ {
				rustTreeKind(w, l, o.N, i, units[i], name, srcPos[l.Name], sinkPos[l.Name])
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	calls := map[string][]string{}
	counts := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		p := rustTreePrefix(l)
		part := fmt.Sprintf("std::rc::Rc<dyn crate::%s::%sPart>", rustMod(0), p)
		var c []string
		for i := 0; i < o.N; i++ {
			typ := fmt.Sprintf("crate::%s::%sK%d", rustMod(rustUnitFile(i, o.PerFile)), p, i)
			value := typ + "::default()"
			if treeDead(o.N, i) {
				value = fmt.Sprintf("%s { own: %s, ..Default::default() }", typ, rustTreeConst(l, i))
			}
			c = append(c, fmt.Sprintf("let k%d = std::rc::Rc::new(%s)", i, value))
		}
		c = append(c, fmt.Sprintf("let mut parts: Vec<%s> = Vec::new()", part))
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("parts.push(k%d.clone())", i))
		}
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("k%d.link(&parts)", i))
		}
		zero := l.Zero
		if l.Name == "string" {
			zero = "String::new()"
		}
		calls[l.Name] = append(c, fmt.Sprintf("parts[0].walk(%s)", zero))
		counts[l.Name] = sh.Sources(o.N)
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%sK%d.walk", p, r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustRun(calls, counts))
	srcs = append(srcs, rustSupport(files)...)
	nl := len(lanes)
	// The driver is one function per lane on top of those of the kinds.
	c := Counts{Functions: (sh.Functions(o.N) + 1) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustTreePrefix is the prefix of the type names of a lane: "" or "S_".
func rustTreePrefix(l Lane) string { return strings.ToUpper(l.Prefix) }

// rustTreeConst is the constant of kind i as a value of the lane.
func rustTreeConst(l Lane, i int) string {
	if l.Name == "string" {
		return fmt.Sprintf(`"%d".to_string()`, 10+i)
	}
	return fmt.Sprint(10 + i)
}

// rustTreeKind writes kind i of n with its methods, and records the positions of its source (unit.Sources, if any) and sink. A live
// kind adds its source to the value; a dead kind takes its source into the field spare, which nothing reads, adds its constant and
// records its field own; the other kinds add their constant.
func rustTreeKind(w *Writer, l Lane, n, i int, unit Unit, file string, srcPos, sinkPos map[int]string) {
	p, dead := rustTreePrefix(l), treeDead(n, i)
	typ := fmt.Sprintf("%sK%d", p, i)
	source := func(before, after string) {
		id := unit.Sources[0]
		w.Tok(before)
		srcPos[id] = w.Tok(l.Source + "(").At(file)
		w.Tok(fmt.Sprintf("%d)%s", id, after))
		w.End()
	}
	// Step takes the constant of kind i without quotes.
	step := "let mut r = " + l.Step("x", fmt.Sprint(10+i)) + ";"

	w.Line("")
	w.Line("#[derive(Default)]")
	w.Line(fmt.Sprintf("pub struct %s {", typ))
	w.Open()
	w.Line(fmt.Sprintf("pub left: RefCell<Option<Rc<dyn %sPart>>>,", p))
	w.Line(fmt.Sprintf("pub right: RefCell<Option<Rc<dyn %sPart>>>,", p))
	w.Line(fmt.Sprintf("pub parent: RefCell<Option<Weak<dyn %sPart>>>,", p))
	w.Line("pub done: Cell<bool>,")
	if dead {
		w.Line(fmt.Sprintf("pub spare: RefCell<%s>,", l.Type))
		w.Line(fmt.Sprintf("pub own: %s,", l.Type))
	}
	w.Close()
	w.Line("}")

	w.Line("")
	w.Line(fmt.Sprintf("impl %sPart for %s {", p, typ))
	w.Open()
	w.Line(fmt.Sprintf("fn each(&self, f: &mut dyn FnMut(&dyn %sPart)) {", p))
	w.Open()
	for _, ref := range []string{"left", "right"} {
		w.Line(fmt.Sprintf("if let Some(c) = self.%s.borrow().as_ref() {", ref))
		w.Line("    f(c.as_ref());")
		w.Line("}")
	}
	w.Line("if let Some(c) = self.parent.borrow().as_ref().and_then(Weak::upgrade) {")
	w.Line("    f(c.as_ref());")
	w.Line("}")
	w.Close()
	w.Line("}")

	w.Line("")
	w.Line(fmt.Sprintf("fn walk(&self, x: %s) -> %s {", l.Type, l.Type))
	w.Open()
	w.Line("if self.done.get() {")
	w.Line("    return x;")
	w.Line("}")
	w.Line("self.done.set(true);")
	recorded, walked := "r", "r"
	if l.Name == "string" {
		recorded, walked = "&r", "r.clone()"
	}
	switch {
	case dead:
		source("self.spare.replace(", ");")
		w.Line(step)
		recorded = "self.own"
		if l.Name == "string" {
			recorded = "&self.own"
		}
	case len(unit.Sources) > 0:
		amp := ""
		if l.Name == "string" {
			amp = "&"
		}
		source("let mut r = x + "+amp, ";")
	default:
		w.Line(step)
	}
	sinkPos[i] = w.Tok(l.Sink + "(").At(file)
	w.Tok(fmt.Sprintf("%d, %s);", i, recorded))
	w.End()
	w.Line(fmt.Sprintf("self.each(&mut |ch| r = ch.walk(%s));", walked))
	w.Line("r")
	w.Close()
	w.Line("}")
	w.Close()
	w.Line("}")

	w.Line("")
	w.Line(fmt.Sprintf("impl %s {", typ))
	w.Open()
	w.Line(fmt.Sprintf("pub fn link(&self, parts: &[Rc<dyn %sPart>]) {", p))
	w.Open()
	if c := 2*i + 1; c < n {
		w.Line(fmt.Sprintf("*self.left.borrow_mut() = Some(parts[%d].clone());", c))
	}
	if c := 2*i + 2; c < n {
		w.Line(fmt.Sprintf("*self.right.borrow_mut() = Some(parts[%d].clone());", c))
	}
	if i > 0 {
		w.Line(fmt.Sprintf("*self.parent.borrow_mut() = Some(Rc::downgrade(&parts[%d]));", (i-1)/2))
	}
	w.Close()
	w.Line("}")
	w.Close()
	w.Line("}")
}
