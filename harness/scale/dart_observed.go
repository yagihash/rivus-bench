package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("dart", "observed", dartObserved)
}

// dartObservedShared are the declarations of one lane that do not grow with N. $P is the lane's prefix and $T its type.
const dartObservedShared = `abstract interface class $PFollower {
  void refresh();
}

class $PItem {
  $PItem(this._held);

  $T _held;
  final List<$PFollower> _followers = [];

  void follow($PFollower next) => _followers.add(next);

  $T get value => _held;

  set value($T next) {
    if (next == value) return;
    _held = next;
    for (final follower in _followers) {
      follower.refresh();
    }
  }
}

class $PWatch implements $PFollower {
  $PWatch(this._from, this._show) : _last = $PItem(_from.value);

  final $PItem _from;
  final void Function($T) _show;
  final $PItem _last;

  @override
  void refresh() {
    final now = _from.value;
    if (now == _last.value) return;
    _last.value = now;
    _show(now);
  }
}
`

// dartObserved renders observed (see observed in shapes.go for the program). observed.dart has, for each lane (string lane
// s_Item, ...), Follower, Item and Watch. The unit files have, for each column, the classes of its computed values (the value k of
// column i is Formula<i*C+k>) and the function column<i>. drive.dart has the driver and, under it, part functions of hookPart
// columns each (dartHookPhase).
func dartObserved(o Options) (Program, error) {
	sh := observed(o.Knobs)
	n, chain, reads := o.N, o.knob("chain"), o.knob("reads")
	lanes := dartLanes(o)
	srcPos := map[string]map[int]string{}  // lane -> source id -> position
	sinkPos := map[string]map[int]string{} // lane -> sink id -> position
	for _, l := range lanes {
		srcPos[l.Name], sinkPos[l.Name] = map[int]string{}, map[int]string{}
	}

	types := &Writer{Indent: "  "}
	for li, l := range lanes {
		if li > 0 {
			types.Line("")
		}
		text := strings.NewReplacer("$P", l.Prefix, "$T", l.Type).Replace(dartObservedShared)
		for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
			types.Line(line)
		}
	}
	srcs := []Source{{"observed.dart", types.Bytes()}}

	var unitPaths []string
	for f := 0; f < dartSplit(n, o.PerFile); f++ {
		name := dartUnitFile(f)
		unitPaths = append(unitPaths, name)
		w := &Writer{Indent: "  "}
		w.Line("import 'bench.dart';")
		w.Line("import 'observed.dart';")
		for i := f * o.PerFile; i < n && i < (f+1)*o.PerFile; i++ {
			for _, l := range lanes {
				for k := range chain {
					dartObservedFormula(w, l, i*chain+k, reads)
				}
				srcPos[l.Name][i], sinkPos[l.Name][i] = dartObservedColumn(w, l, i, chain, reads, name)
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}

	drive := &Writer{Indent: "  "}
	drive.Line("import 'bench.dart';")
	for _, p := range unitPaths {
		drive.Line(fmt.Sprintf("import '%s';", p))
	}
	funcs := 0 // the functions of all lanes besides those of the shape's table
	for _, l := range lanes {
		p := l.Prefix
		root, made := dartHookPhase(drive, p+"drivePart", "", "", dartSplit(n, hookPart), func(part int) {
			for i := part * hookPart; i < min(n, (part+1)*hookPart); i++ {
				drive.Line(fmt.Sprintf("%scolumn%d();", p, i))
			}
		})
		drive.Line("")
		drive.Line(fmt.Sprintf("void %sdrive() {", p))
		drive.Line("  " + root + "();")
		drive.Line("}")
		funcs += made + 1
	}

	run := dartRunPaths([]string{"drive.dart"}, lanes, sh.Sources(n), func(l Lane) []string { return []string{l.Prefix + "drive();"} })
	srcs = append(srcs, Source{"drive.dart", drive.Bytes()}, Source{"bench.dart", []byte(dartBench)}, run)

	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(n, l.Name) {
			r.Func = fmt.Sprintf("%scolumn%d", l.Prefix, r.SinkID)
			r.Source, r.Sink = srcPos[l.Name][r.SrcID], sinkPos[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(n)*nl + funcs, Types: sh.Types(n) * nl, Sources: sh.Sources(n) * nl, Sinks: sh.Sinks(n) * nl}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// dartObservedFormula writes the class Formula<id> of one computed value, which reads one or two values (reads).
func dartObservedFormula(w *Writer, l Lane, id, reads int) {
	name := fmt.Sprintf("%sFormula%d", l.Prefix, id)
	params, value := "this._left", "_left.value"
	if reads == 2 {
		params, value = "this._left, this._right", "_left.value + _right.value"
	}
	w.Line("")
	w.Line(fmt.Sprintf("class %s extends %sItem implements %sFollower {", name, l.Prefix, l.Prefix))
	w.Open()
	w.Line(fmt.Sprintf("%s(%s) : super(%s);", name, params, l.Zero))
	w.Line("")
	w.Line(fmt.Sprintf("final %sItem _left;", l.Prefix))
	if reads == 2 {
		w.Line(fmt.Sprintf("final %sItem _right;", l.Prefix))
	}
	w.Line("bool _ready = false;")
	w.Line("")
	w.Line("@override")
	w.Line(l.Type + " get value {")
	w.Open()
	w.Line("if (!_ready) {")
	w.Line("  _ready = true;")
	w.Line("  value = " + value + ";")
	w.Line("}")
	w.Line("return super.value;")
	w.Close()
	w.Line("}")
	w.Line("")
	w.Line("@override")
	w.Line("void refresh() {")
	w.Line("  value = " + value + ";")
	w.Line("}")
	w.Close()
	w.Line("}")
}

// dartObservedColumn writes the function column<i> and returns the positions of its source and its sink.
func dartObservedColumn(w *Writer, l Lane, i, chain, reads int, file string) (source, sink string) {
	p := l.Prefix
	w.Line("")
	w.Line(fmt.Sprintf("void %scolumn%d() {", p, i))
	w.Open()
	w.Line(fmt.Sprintf("final base = %sItem(%s);", p, l.Zero))
	if reads == 2 {
		w.Line(fmt.Sprintf("final other = %sItem(%s);", p, l.Lit))
	}
	last := "base"
	for k := range chain {
		step := fmt.Sprintf("step%d", k)
		args := last
		if reads == 2 {
			args += ", other"
		}
		w.Line(fmt.Sprintf("final %s = %sFormula%d(%s);", step, p, i*chain+k, args))
		w.Line(fmt.Sprintf("%s.follow(%s);", last, step))
		if reads == 2 {
			w.Line(fmt.Sprintf("other.follow(%s);", step))
		}
		last = step
	}
	w.Tok(fmt.Sprintf("%s.follow(%sWatch(%s, (v) => ", last, p, last))
	sink = w.Tok(l.Sink + "(").At(file)
	w.Tok(fmt.Sprintf("%d, v)));", i))
	w.End()
	w.Tok("base.value = ")
	source = w.Tok(l.Source + "(").At(file)
	w.Tok(fmt.Sprintf("%d);", i))
	w.End()
	w.Close()
	w.Line("}")
	return source, sink
}
