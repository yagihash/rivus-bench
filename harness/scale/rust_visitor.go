package scale

import "fmt"

func init() {
	RegisterShape("rust", "visitor", rustVisitor)
}

// rustVisitor renders visitor (see visitor in shapes.go for the program), as goVisitor does. For each lane (string lane S_Node,
// S_V<i>, ...), nodes.rs has the traits Node and Visitor, the node structs N<k> with their accept, and the leaf. The unit files have
// visitor i as the struct V<i> with its K methods. drive.rs has the driver, which builds the chain of nodes in one expression, and,
// above part functions of hookPart visitors (rustHookPhase), build, which pushes the visitors on a Vec, and with -switch 1 link,
// which sets the next one of each. The Vec owns the visitors, so next is a Weak, in a RefCell because it is set after they are made;
// link reaches a visitor's own type through Any, a supertrait of Visitor in that form only.
func rustVisitor(o Options) (Program, error) {
	sh := visitor(o.Knobs)
	n, kinds, switched := o.N, o.knob("kinds"), o.knob("switch") == 1
	lanes := rustLanes(o)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}

	target, pass := "", "" // the parameter and the argument that -switch 1 adds
	if switched {
		target, pass = ", t: i64", ", t"
	}
	block := func(w *Writer, head string, body func()) {
		w.Line("")
		w.Line(head + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}

	nodes := &Writer{Indent: "    "}
	for _, l := range lanes {
		p, t := rustTreePrefix(l), l.Type
		accept := fmt.Sprintf("fn accept(&self, v: &dyn %sVisitor, x: %s%s) -> %s", p, t, target, t)
		super := ""
		if switched {
			super = ": std::any::Any"
		}
		block(nodes, fmt.Sprintf("pub trait %sNode", p), func() { nodes.Line(accept + ";") })
		block(nodes, fmt.Sprintf("pub trait %sVisitor%s", p, super), func() {
			for k := range kinds {
				nodes.Line(fmt.Sprintf("fn visit%d(&self, n: &%sN%d, x: %s%s) -> %s;", k, p, k, t, target, t))
			}
		})
		for k := range kinds {
			block(nodes, fmt.Sprintf("pub struct %sN%d", p, k), func() { nodes.Line(fmt.Sprintf("pub child: Box<dyn %sNode>,", p)) })
			block(nodes, fmt.Sprintf("impl %sNode for %sN%d", p, p, k), func() {
				block(nodes, accept, func() { nodes.Line(fmt.Sprintf("v.visit%d(self, x%s)", k, pass)) })
			})
		}
		nodes.Line("")
		nodes.Line(fmt.Sprintf("pub struct %sLeaf;", p))
		block(nodes, fmt.Sprintf("impl %sNode for %sLeaf", p, p), func() {
			block(nodes, accept, func() { nodes.Line("x") })
		})
	}
	srcs := []Source{{"nodes.rs", nodes.Bytes()}}

	var mods []string
	for f := 0; f < rustFiles(n, o.PerFile); f++ {
		name := rustFile(f)
		mods = append(mods, rustMod(f))
		w := &Writer{Indent: "    "}
		if switched {
			w.Line("use std::cell::RefCell;")
			w.Line("use std::rc::Weak;")
		}
		w.Line(rustUses(lanes))
		w.Line("use crate::nodes::*;")
		for i := f * o.PerFile; i < n && rustUnitFile(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				rustVisitorStruct(w, l, n, kinds, i, switched, name, srcPos[l.Name], sinkPos[l.Name])
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	drive := &Writer{Indent: "    "}
	var sources, sinks []string
	for _, l := range lanes {
		sources, sinks = append(sources, l.Source), append(sinks, l.Sink)
	}
	if switched {
		drive.Line("use std::any::Any;")
	}
	drive.Line("use std::rc::Rc;")
	drive.Line("use crate::" + rustUseList("bench", append(sinks, sources...)) + ";")
	drive.Line("use crate::nodes::*;")
	for _, m := range mods {
		drive.Line("use crate::" + m + "::*;")
	}
	units := rustFiles(n, hookPart)
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		f, p := l.Prefix, rustTreePrefix(l)
		phase := func(name, params string, body func(i int)) string {
			root, made := rustHookPhase(drive, f+name, params, "vs", units, func(part int) {
				for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
					body(i)
				}
			})
			funcs += made
			return root
		}
		build := phase("build", "vs: &mut Vec<Rc<dyn "+p+"Visitor>>", func(i int) {
			drive.Line(fmt.Sprintf("vs.push(Rc::new(%sV%d::default()));", p, i))
		})
		link := ""
		if switched {
			link = phase("link", "vs: &[Rc<dyn "+p+"Visitor>]", func(i int) {
				drive.Line(fmt.Sprintf("let v%d: &dyn Any = vs[%d].as_ref();", i, i))
				drive.Line(fmt.Sprintf("*v%d.downcast_ref::<%sV%d>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[%d]));",
					i, p, i, visitorNext(n, i)))
			})
		}
		block(drive, fmt.Sprintf("pub fn %sdrive()", f), func() {
			drive.Line(fmt.Sprintf("let mut vs: Vec<Rc<dyn %sVisitor>> = Vec::new();", p))
			drive.Line(build + "(&mut vs);")
			if switched {
				drive.Line(link + "(&vs);")
			}
			root := p + "Leaf"
			for k := kinds - 1; k >= 0; k-- {
				root = fmt.Sprintf("%sN%d { child: Box::new(%s) }", p, k, root)
			}
			drive.Line("let root = " + root + ";")
			if switched {
				lit := l.Lit
				if l.Name == "string" {
					lit += ".to_string()"
				}
				drive.Line("for v in &vs {")
				drive.Line("    root.accept(v.as_ref(), " + lit + ", -1);")
				drive.Line("}")
			}
			drive.Tok("let mut x = ")
			srcPos[l.Name][n] = drive.Tok(l.Source + "(").At("drive.rs")
			drive.Tok(fmt.Sprintf("%d);", n))
			drive.End()
			if switched {
				drive.Line(fmt.Sprintf("for i in 0..%d_usize {", n))
				drive.Line(fmt.Sprintf("    x = root.accept(vs[i - i %% %d].as_ref(), x, i as i64);", kinds)) // visitorStart
			} else {
				drive.Line("for v in &vs {")
				drive.Line("    x = root.accept(v.as_ref(), x);")
			}
			drive.Line("}")
			sinkPos[l.Name][visitorFinal(n)] = drive.Tok(l.Sink + "(").At("drive.rs")
			drive.Tok(fmt.Sprintf("%d, %sx);", visitorFinal(n), ampOf(l)))
			drive.End()
		})
		funcs++ // the driver
	}

	calls := map[string][]string{}
	counts := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		calls[l.Name] = []string{"crate::drive::" + l.Prefix + "drive()"}
		counts[l.Name] = sh.Sources(n)
		for _, r := range sh.Rows(n, l.Name) {
			switch i := r.SinkID; {
			case i == visitorFinal(n):
				r.Func = l.Prefix + "drive"
			default:
				if i > n {
					i -= visitorSpare(n, 0)
				}
				r.Func = fmt.Sprintf("%sV%d.visit%d", rustTreePrefix(l), i, visitorKind(i, kinds))
			}
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, Source{"drive.rs", drive.Bytes()}, rustRun(calls, counts))
	srcs = append(srcs, rustSupportMods(append(mods, "nodes", "drive"))...)
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustVisitorStruct writes visitor i of n with its methods, and records the positions of its source and of its two sinks.
func rustVisitorStruct(w *Writer, l Lane, n, kinds, i int, switched bool, file string, srcPos, sinkPos map[int]string) {
	p, t := rustTreePrefix(l), l.Type
	typ := fmt.Sprintf("%sV%d", p, i)
	self, target, pass := "self", "", ""
	if switched {
		self, target, pass = "next.as_ref()", ", t: i64", ", t"
	}
	w.Line("")
	w.Line("#[derive(Default)]")
	w.Line(fmt.Sprintf("pub struct %s {", typ))
	w.Open()
	w.Line("pub spare: " + t + ",")
	if switched {
		w.Line(fmt.Sprintf("pub next: RefCell<Option<Weak<dyn %sVisitor>>>,", p))
	}
	w.Close()
	w.Line("}")
	w.Line("")
	w.Line(fmt.Sprintf("impl %sVisitor for %s {", p, typ))
	w.Open()
	for k := range kinds {
		if k > 0 {
			w.Line("")
		}
		w.Line(fmt.Sprintf("fn visit%d(&self, n: &%sN%d, x: %s%s) -> %s {", k, p, k, t, target, t))
		w.Open()
		if switched {
			w.Line("let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();")
		}
		child := fmt.Sprintf("n.child.accept(%s, x%s)", self, pass)
		if k != visitorKind(i, kinds) {
			w.Line(child)
		} else {
			w.Line("let r = " + child + ";")
			if switched {
				w.Line(fmt.Sprintf("if t != %d {", i))
				w.Line("    return r;")
				w.Line("}")
			}
			for _, s := range []struct {
				id    int
				value string
			}{{i, "r"}, {visitorSpare(n, i), "self.spare"}} {
				sinkPos[s.id] = w.Tok(l.Sink + "(").At(file)
				w.Tok(fmt.Sprintf("%d, %s%s);", s.id, ampOf(l), s.value))
				w.End()
			}
			if !visitorDead(i) {
				w.Tok("r + " + ampOf(l))
			}
			srcPos[i] = w.Tok(l.Source + "(").At(file)
			w.Tok(fmt.Sprintf("%d)", i))
			w.End()
		}
		w.Close()
		w.Line("}")
	}
	w.Close()
	w.Line("}")
}
