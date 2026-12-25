package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("rust", "observed", rustObserved)
}

// rustObservedShared are the declarations of one lane that do not grow with N. $P is the lane's prefix of a type, $T its type,
// $C the cell of a held value, $G reads that cell out of held, $W writes next into it and $K is what copies a value that is
// used again. Observable is the trait that reads and writes a value: its set is a default method, so each type that implements
// it has its own, which calls that type's value, and getter and setter call each other. The subscribers are Weak, since a
// computed value holds the value it reads; the function column<i> keeps them alive. set clones the list, so that no borrow is
// held across a call to a subscriber.
const rustObservedShared = `pub trait $PFollower {
    fn refresh(&self);
}

pub trait $PObservable {
    fn item(&self) -> &$PItem;

    fn value(&self) -> $T;

    fn set(&self, next: $T) {
        if next == self.value() {
            return;
        }
        $W;
        let followers = self.item().followers.borrow().clone();
        for follower in followers {
            if let Some(follower) = follower.upgrade() {
                follower.refresh();
            }
        }
    }
}

pub struct $PItem {
    pub held: $C<$T>,
    pub followers: RefCell<Vec<Weak<dyn $PFollower>>>,
}

impl $PItem {
    pub fn new(held: $T) -> $PItem {
        $PItem { held: $C::new(held), followers: RefCell::new(Vec::new()) }
    }

    pub fn follow<F: $PFollower + 'static>(&self, next: &Rc<F>) {
        let next = Rc::downgrade(next);
        self.followers.borrow_mut().push(next);
    }
}

impl $PObservable for $PItem {
    fn item(&self) -> &$PItem {
        self
    }

    fn value(&self) -> $T {
        self.$G
    }
}

pub struct $PWatch {
    from: Rc<dyn $PObservable>,
    show: Box<dyn Fn($T)>,
    last: $PItem,
}

impl $PWatch {
    pub fn new(from: Rc<dyn $PObservable>, show: Box<dyn Fn($T)>) -> $PWatch {
        let last = $PItem::new(from.value());
        $PWatch { from, show, last }
    }
}

impl $PFollower for $PWatch {
    fn refresh(&self) {
        let now = self.from.value();
        if now == self.last.value() {
            return;
        }
        self.last.set(now$K);
        (self.show)(now);
    }
}
`

// rustObserved renders observed (see observed in shapes.go for the program), as dartObserved does. observed.rs has, for each
// lane (string lane S_Item, ...), the traits Follower and Observable, Item and Watch. The unit files have, for each column, the
// types of its computed values (the value k of column i is Formula<i*C+k>) and the function column<i>. drive.rs has the driver
// and, above it, part functions of hookPart columns each (rustHookPhase).
func rustObserved(o Options) (Program, error) {
	sh := observed(o.Knobs)
	n, chain, reads := o.N, o.knob("chain"), o.knob("reads")
	lanes := rustLanes(o)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}

	types := &Writer{Indent: "    "}
	cells := []string{"RefCell"}
	for _, l := range lanes {
		if l.Name == "int" {
			cells = []string{"Cell", "RefCell"}
		}
	}
	types.Line("use std::" + rustUseList("cell", cells) + ";")
	types.Line("use std::rc::{Rc, Weak};")
	for _, l := range lanes {
		types.Line("")
		get, write, clone := "held.get()", "self.item().held.set(next)", ""
		if l.Name == "string" {
			get, write, clone = "held.borrow().clone()", "*self.item().held.borrow_mut() = next", ".clone()"
		}
		text := strings.NewReplacer("$P", strings.ToUpper(l.Prefix), "$T", l.Type, "$C", rustHookCell(l), "$G", get,
			"$W", write, "$K", clone).Replace(rustObservedShared)
		for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
			types.Line(line)
		}
	}
	srcs := []Source{{"observed.rs", types.Bytes()}}

	var unitMods []string
	for f := 0; f < rustFiles(n, o.PerFile); f++ {
		file := rustFile(f)
		unitMods = append(unitMods, rustMod(f))
		w := &Writer{Indent: "    "}
		w.Line("use std::cell::Cell;")
		w.Line("use std::rc::Rc;")
		w.Line(rustUses(lanes))
		w.Line("use crate::observed::*;")
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				for k := range chain {
					rustObservedFormula(w, l, i*chain+k, reads)
				}
				srcPos[l.Name][i], sinkPos[l.Name][i] = rustObservedColumn(w, l, i, chain, reads, file)
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}

	drive := &Writer{Indent: "    "}
	for i, m := range unitMods {
		if i > 0 {
			drive.Line("")
		}
		drive.Line("use crate::" + m + "::*;")
	}
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		root, made := rustHookPhase(drive, p+"drive_part", "", "", rustFiles(n, hookPart), func(part int) {
			for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
				drive.Line(fmt.Sprintf("%scolumn%d();", p, i))
			}
		})
		drive.Line("")
		drive.Line(fmt.Sprintf("pub fn %sdrive() {", p))
		drive.Line("    " + root + "();")
		drive.Line("}")
		// and drive, Item::new, Watch::new and the item() of Item and of every computed value
		funcs += made + 3 + n*chain + 1
	}

	calls := map[string][]string{}
	counts := map[string]int{}
	var flows []Flow
	for _, l := range lanes {
		calls[l.Name] = []string{"crate::drive::" + l.Prefix + "drive()"}
		counts[l.Name] = sh.Sources(n)
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = fmt.Sprintf("%scolumn%d", l.Prefix, r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, Source{"drive.rs", drive.Bytes()}, rustRun(calls, counts))
	srcs = append(srcs, rustSupportMods(append([]string{"observed", "drive"}, unitMods...))...)
	nl := len(lanes)
	// Observable is one type more than the table's, in each lane.
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: (sh.Types(n) + 1) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustObservedFormula writes the type Formula<id> of one computed value, which reads one or two values (reads).
func rustObservedFormula(w *Writer, l Lane, id, reads int) {
	p := strings.ToUpper(l.Prefix)
	name := fmt.Sprintf("%sFormula%d", p, id)
	value, get := "self.left.value()", "self.item.held.get()"
	if reads == 2 {
		value += " + " + ampOf(l) + "self.right.value()"
	}
	if l.Name == "string" {
		get = "self.item.held.borrow().clone()"
	}
	block := func(head string, body func()) {
		w.Line(head + " {")
		w.Open()
		body()
		w.Close()
		w.Line("}")
	}
	w.Line("")
	block("pub struct "+name, func() {
		w.Line("item: " + p + "Item,")
		w.Line("left: Rc<dyn " + p + "Observable>,")
		if reads == 2 {
			w.Line("right: Rc<dyn " + p + "Observable>,")
		}
		w.Line("ready: Cell<bool>,")
	})
	w.Line("")
	block(fmt.Sprintf("impl %sObservable for %s", p, name), func() {
		block(fmt.Sprintf("fn item(&self) -> &%sItem", p), func() { w.Line("&self.item") })
		w.Line("")
		block("fn value(&self) -> "+l.Type, func() {
			block("if !self.ready.get()", func() {
				w.Line("self.ready.set(true);")
				w.Line("self.set(" + value + ");")
			})
			w.Line(get)
		})
	})
	w.Line("")
	block(fmt.Sprintf("impl %sFollower for %s", p, name), func() {
		block("fn refresh(&self)", func() { w.Line("self.set(" + value + ");") })
	})
}

// rustObservedColumn writes the function column<i> and returns the positions of its source and its sink.
func rustObservedColumn(w *Writer, l Lane, i, chain, reads int, file string) (source, sink string) {
	p := strings.ToUpper(l.Prefix)
	zero, lit, arg := rustTostringZero(l), l.Lit, "v"
	if l.Name == "string" {
		lit, arg = l.Lit+".to_string()", "&v"
	}
	w.Line("")
	w.Line(fmt.Sprintf("pub fn %scolumn%d() {", l.Prefix, i))
	w.Open()
	w.Line(fmt.Sprintf("let base = Rc::new(%sItem::new(%s));", p, zero))
	if reads == 2 {
		w.Line(fmt.Sprintf("let other = Rc::new(%sItem::new(%s));", p, lit))
	}
	last, subscribed := "base", "base" // the value the next one reads, and its Item
	for k := range chain {
		step := fmt.Sprintf("step%d", k)
		fields := fmt.Sprintf("item: %sItem::new(%s), left: %s.clone()", p, zero, last)
		if reads == 2 {
			fields += ", right: other.clone()"
		}
		w.Line(fmt.Sprintf("let %s = Rc::new(%sFormula%d { %s, ready: Cell::new(false) });", step, p, i*chain+k, fields))
		w.Line(fmt.Sprintf("%s.follow(&%s);", subscribed, step))
		if reads == 2 {
			w.Line(fmt.Sprintf("other.follow(&%s);", step))
		}
		last, subscribed = step, step+".item"
	}
	w.Tok(fmt.Sprintf("let watch = Rc::new(%sWatch::new(%s.clone(), Box::new(|v| ", p, last))
	sink = w.Tok(l.Sink + "(").At(file)
	w.Tok(fmt.Sprintf("%d, %s))));", i, arg))
	w.End()
	w.Line(subscribed + ".follow(&watch);")
	w.Tok("base.set(")
	source = w.Tok(l.Source + "(").At(file)
	w.Tok(fmt.Sprintf("%d));", i))
	w.End()
	w.Close()
	w.Line("}")
	return source, sink
}
