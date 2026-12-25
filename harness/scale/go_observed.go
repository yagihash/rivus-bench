package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("go", "observed", goObserved)
}

// goObservedShared are the declarations of one lane that do not grow with N. $P is the lane's prefix and $T its type. Embedding
// does not override, so Item keeps the value it belongs to (self) and Set reads through it: for a computed value, which embeds
// Item, Set then calls that type's own Value, and getter and setter call each other.
const goObservedShared = `type $PFollower interface {
	Refresh()
}

type $PGetter interface {
	Value() $T
}

type $PItem struct {
	self      $PGetter
	held      $T
	followers []$PFollower
}

func $PnewItem(held $T) *$PItem {
	it := &$PItem{held: held}
	it.self = it
	return it
}

func (it *$PItem) Follow(next $PFollower) { it.followers = append(it.followers, next) }

func (it *$PItem) Value() $T { return it.held }

func (it *$PItem) Set(next $T) {
	if next == it.self.Value() {
		return
	}
	it.held = next
	for _, follower := range it.followers {
		follower.Refresh()
	}
}

type $PWatch struct {
	from $PGetter
	show func($T)
	last *$PItem
}

func $PnewWatch(from $PGetter, show func($T)) *$PWatch {
	return &$PWatch{from: from, show: show, last: $PnewItem(from.Value())}
}

func (w *$PWatch) Refresh() {
	now := w.from.Value()
	if now == w.last.Value() {
		return
	}
	w.last.Set(now)
	w.show(now)
}
`

// goObserved renders observed (see observed in shapes.go for the program). observed.go has, for each lane (string lane s_Item,
// ...), Follower, Getter, Item and Watch. The unit files have, for each column, the types of its computed values (the value k of
// column i is Formula<i*C+k>) and the function column<i>. drive.go has the driver and, under it, part functions of hookPart
// columns each (goHookPhase).
func goObserved(o Options) (Program, error) {
	sh := observed(o.Knobs)
	n, chain, reads := o.N, o.knob("chain"), o.knob("reads")
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}

	types := &Writer{Indent: "\t"}
	types.Line("package main")
	for _, l := range lanes {
		types.Line("")
		text := strings.NewReplacer("$P", l.Prefix, "$T", l.Type).Replace(goObservedShared)
		for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
			types.Line(line)
		}
	}
	srcs := []Source{{"observed.go", types.Bytes()}}

	for f := 0; f < goFiles(n, o.PerFile); f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		for i := f * o.PerFile; i < n && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				for k := range chain {
					goObservedFormula(w, l, i*chain+k, reads)
				}
				srcPos[l.Name][i], sinkPos[l.Name][i] = goObservedColumn(w, l, i, chain, reads, name)
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	drive := &Writer{Indent: "\t"}
	drive.Line("package main")
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		root, made := goHookPhase(drive, p+"drivePart", "", "", goFiles(n, hookPart), func(part int) {
			for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
				drive.Line(fmt.Sprintf("%scolumn%d()", p, i))
			}
		})
		drive.Line("")
		drive.Line(fmt.Sprintf("func %sdrive() {", p))
		drive.Line("\t" + root + "()")
		drive.Line("}")
		funcs += made + 3 // and drive, newItem and newWatch
	}

	run := goRun(lanes, sh.Sources(n), nil, func(l Lane) []string { return []string{l.Prefix + "drive()"} })
	srcs = append(srcs, Source{"drive.go", drive.Bytes()}, Source{"bench.go", []byte(goBench)}, run, mod)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = fmt.Sprintf("%scolumn%d", l.Prefix, r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	// Getter is one type more than the table's, in each lane.
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: (sh.Types(n) + 1) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// goObservedFormula writes the type Formula<id> of one computed value, which reads one or two values (reads).
func goObservedFormula(w *Writer, l Lane, id, reads int) {
	p := l.Prefix
	name := fmt.Sprintf("%sFormula%d", p, id)
	value := "f.left.Value()"
	w.Line("")
	w.Line(fmt.Sprintf("type %s struct {", name))
	w.Open()
	w.Line(p + "Item")
	w.Line("left  " + p + "Getter")
	if reads == 2 {
		value += " + f.right.Value()"
		w.Line("right " + p + "Getter")
	}
	w.Line("ready bool")
	w.Close()
	w.Line("}")
	w.Line("")
	w.Line(fmt.Sprintf("func (f *%s) Value() %s {", name, l.Type))
	w.Open()
	w.Line("if !f.ready {")
	w.Line("\tf.ready = true")
	w.Line("\tf.Set(" + value + ")")
	w.Line("}")
	w.Line("return f." + p + "Item.Value()")
	w.Close()
	w.Line("}")
	w.Line("")
	w.Line(fmt.Sprintf("func (f *%s) Refresh() {", name))
	w.Line("\tf.Set(" + value + ")")
	w.Line("}")
}

// goObservedColumn writes the function column<i> and returns the positions of its source and its sink.
func goObservedColumn(w *Writer, l Lane, i, chain, reads int, file string) (source, sink string) {
	p := l.Prefix
	w.Line("")
	w.Line(fmt.Sprintf("func %scolumn%d() {", p, i))
	w.Open()
	w.Line(fmt.Sprintf("base := %snewItem(%s)", p, l.Zero))
	if reads == 2 {
		w.Line(fmt.Sprintf("other := %snewItem(%s)", p, l.Lit))
	}
	last := "base"
	for k := range chain {
		step := fmt.Sprintf("step%d", k)
		fields := "left: " + last
		if reads == 2 {
			fields += ", right: other"
		}
		w.Line(fmt.Sprintf("%s := &%sFormula%d{%s}", step, p, i*chain+k, fields))
		w.Line(fmt.Sprintf("%s.self = %s", step, step))
		w.Line(fmt.Sprintf("%s.Follow(%s)", last, step))
		if reads == 2 {
			w.Line(fmt.Sprintf("other.Follow(%s)", step))
		}
		last = step
	}
	w.Tok(fmt.Sprintf("%s.Follow(%snewWatch(%s, func(v %s) { ", last, p, last, l.Type))
	sink = w.Tok(l.Sink + "(").At(file)
	w.Tok(fmt.Sprintf("%d, v) }))", i))
	w.End()
	w.Tok("base.Set(")
	source = w.Tok(l.Source + "(").At(file)
	w.Tok(fmt.Sprintf("%d))", i))
	w.End()
	w.Close()
	w.Line("}")
	return source, sink
}
