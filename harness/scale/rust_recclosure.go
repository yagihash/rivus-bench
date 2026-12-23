package scale

import "fmt"

func init() { RegisterShape("rust", "recclosure", renderRustRecclosure) }

// renderRustRecclosure is the shape `recclosure` (see recclosure in shapes.go). Copy i has the struct Node<i> (string lane
// s_Node<i>) with the F fields a0..a(F-1), next and later, the associated function read(this, other, left) and the unit u<i>.
// The objects are Rc<RefCell<..>>; the stored closure holds clones of them, so each copy leaks a cycle, which safe Rust allows.
func renderRustRecclosure(o Options) (Program, error) {
	lanes := rustLanes(o)
	files := rustFiles(o.N, o.PerFile)
	f := o.knob("fields")
	shape, _ := ShapeByName("recclosure")
	src, sink := map[string]map[int]string{}, map[string]map[int]string{}
	calls := map[string][]string{}
	sources := map[string]int{}
	var srcs []Source
	for fi := 0; fi < files; fi++ {
		w := &Writer{Indent: "    "}
		file := rustFile(fi)
		w.Line("use std::cell::RefCell;")
		w.Line("use std::rc::Rc;")
		w.Line("")
		w.Line(rustUses(lanes))
		for i := fi * o.PerFile; i < o.N && i < (fi+1)*o.PerFile; i++ {
			for _, l := range lanes {
				if src[l.Name] == nil {
					src[l.Name], sink[l.Name] = map[int]string{}, map[int]string{}
				}
				// a String is cloned where an i64 is copied
				clone := ""
				if l.Name == "string" {
					clone = ".clone()"
				}
				node := fmt.Sprintf("%sNode%d", l.Prefix, i)
				newNode := fmt.Sprintf("Rc::new(RefCell::new(%s::default()))", node)
				w.Line("")
				w.Line("#[derive(Default)]")
				w.Line("pub struct " + node + " {")
				w.Open()
				for a := range f {
					w.Line(fmt.Sprintf("a%d: %s,", a, l.Type))
				}
				w.Line("next: Option<Rc<RefCell<" + node + ">>>,")
				w.Line("later: Option<Box<dyn Fn()>>,")
				w.Close()
				w.Line("}")

				w.Line("")
				w.Line("impl " + node + " {")
				w.Open()
				w.Line(fmt.Sprintf("fn read(this: &Rc<RefCell<%s>>, other: &Rc<RefCell<%s>>, left: i64) -> %s {", node, node, l.Type))
				w.Open()
				for a := range f {
					w.Line(fmt.Sprintf("let a%d = this.borrow().a%d%s;", a, a, clone))
				}
				w.Line("let nx = this.borrow().next.clone();")
				w.Line("let to = Rc::clone(other);")
				w.Line("let me = Rc::clone(this);")
				ret := "a0"
				if clone != "" { // the closure takes a0, so the value to return is set aside
					ret = "out"
					w.Line("let out = a0.clone();")
				}
				w.Line("other.borrow_mut().later = Some(Box::new(move || {")
				w.Open()
				for a := range f {
					w.Line(fmt.Sprintf("to.borrow_mut().a%d = a%d%s;", a, a, clone))
				}
				w.Line("me.borrow_mut().next = nx.clone();")
				w.Close()
				w.Line("}));")
				w.Line("if left > 0 {")
				w.Open()
				w.Line(fmt.Sprintf("%s::read(other, &%s, left - 1);", node, newNode))
				w.Close()
				w.Line("}")
				w.Line(ret)
				w.Close()
				w.Line("}")
				w.Close()
				w.Line("}")

				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su%d() {", l.Prefix, i))
				w.Open()
				for at, obj := range []struct{ val, name string }{{"k", "n"}, {"j", "m"}} {
					w.Tok("let " + obj.val + " = ")
					src[l.Name][2*i+at] = w.Tok(l.Source + "(").At(file)
					w.Tok(fmt.Sprintf("%d);", 2*i+at))
					w.End()
					w.Line(fmt.Sprintf("let %s = %s;", obj.name, newNode))
					for a := range f {
						w.Line(fmt.Sprintf("%s.borrow_mut().a%d = %s%s;", obj.name, a, obj.val, clone))
					}
				}
				w.Line("n.borrow_mut().next = Some(Rc::clone(&m));")
				sink[l.Name][i] = w.Tok(l.Sink + "(").At(file)
				w.Tok(fmt.Sprintf("%d, %s%s::read(&n, &n, %d));", i, ampOf(l), node, recclosureDepth))
				w.End()
				w.Close()
				w.Line("}")
				calls[l.Name] = append(calls[l.Name], fmt.Sprintf("crate::%s::%su%d()", rustMod(fi), l.Prefix, i))
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	var flows []Flow
	for _, l := range lanes {
		sources[l.Name] = shape.Sources(o.N)
		for _, r := range shape.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID)
			r.Source, r.Sink = src[l.Name][r.SrcID], sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustSupport(files)...)
	srcs = append(srcs, rustRun(calls, sources))
	n := len(lanes)
	c := Counts{Functions: shape.Functions(o.N) * n, Types: shape.Types(o.N) * n, Sources: shape.Sources(o.N) * n, Sinks: shape.Sinks(o.N) * n}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}
