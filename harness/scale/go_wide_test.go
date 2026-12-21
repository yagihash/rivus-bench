package scale

import (
	"go/format"
	"strings"
	"testing"
)

func wideProgram(t *testing.T, n int, k KnobSet) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "go", Shape: "wide", N: n, Knobs: k, PerFile: 5, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestWideKnobTable: the table drives the refusals, and a flag that a shape does not take is refused.
func TestWideKnobTable(t *testing.T) {
	for _, c := range []struct {
		o    Options
		want string
	}{
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"fields": 1}}, "-fields 1: must be from 2 to 256"},
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"nest": 65}}, "-nest 65: must be from 0 to 64"},
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"hops": 0}}, "-hops 0: must be from 1 to 100000"},
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"fields": 256, "nest": 40}}, "slots, at most 8192"},
		{Options{Lang: "go", Shape: "chain", N: 3, Knobs: KnobSet{"hops": 2}}, "-hops 2: only wide takes it"},
		{Options{Lang: "go", Shape: "wide", N: 3, Pkgs: 2}, "-pkgs 2"},
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"bogus": 1}}, "not a size flag"},
	} {
		if err := c.o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: got %v, want %q", c.o.Knobs, err, c.want)
		}
	}
	if err := (Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"fields": 256, "nest": 31}}).Validate(); err != nil {
		t.Errorf("S = 8192 is allowed: %v", err)
	}
}

// TestGoWideSeries: sweeping one knob moves only the counts it should; the others stay at their defaults. The sources are gofmt text.
func TestGoWideSeries(t *testing.T) {
	base := wideProgram(t, 12, nil)
	if m := base.Meta; m.Counts.Slots != 24 || m.Counts.Types != 6 || m.Counts.Functions != 130 {
		t.Errorf("defaults: %+v", m)
	}
	for _, c := range []struct {
		knob        string
		vals        []int
		slots, hops int // what the knob moves: S per unit of the knob, H per unit
	}{
		{"fields", []int{4, 8, 16, 32}, 3, 0},
		{"nest", []int{1, 2, 4, 8}, 8, 0},
		{"hops", []int{10, 20, 40, 80}, 0, 1},
	} {
		for _, v := range c.vals {
			p := wideProgram(t, 12, KnobSet{c.knob: v})
			ws := wideSize(KnobSet{c.knob: v})
			ct := p.Meta.Counts
			if ct.Slots != ws.Slots() || ct.Functions != 2*(12+ws.Funcs()) || ct.Types != 2*ws.Types() || ct.Rows != 72 || ct.Sinks != 48 || ct.Sources != 24 {
				t.Errorf("-%s %d: counts %+v", c.knob, v, ct)
			}
			for _, s := range p.Sources {
				if strings.HasSuffix(s.Name, ".go") {
					if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
						t.Errorf("-%s %d: %s is not gofmt text: %v", c.knob, v, s.Name, err)
					}
				}
			}
		}
	}
	min := wideProgram(t, 3, MinKnobs("wide"))
	if m := min.Meta; m.Fields != 2 || m.Depth == nil || *m.Depth != 0 || m.Hops != 1 || m.Counts.Slots != 2 {
		t.Errorf("n3-min meta %+v", m)
	}
	if m := wideProgram(t, 3, nil).Meta; m.Fields != 8 || *m.Depth != 2 || m.Hops != 4 {
		t.Errorf("defaults in meta: %+v", m)
	}
	if m := bigdepProgram(t, 3, 0, "both").Meta; m.Fields != 0 || m.Depth != nil || m.Hops != 0 || m.Counts.Slots != 0 {
		t.Errorf("a shape without knobs has no knob keys: %+v", m)
	}
}

// TestWideRows: one positive per caller, the sibling slot is a dry sink with a control, so three rows per caller and lane.
func TestWideRows(t *testing.T) {
	p := wideProgram(t, 12, nil)
	pos := 0
	for _, r := range p.Flows {
		if r.Flow {
			pos++
			if r.SinkID != 2*r.SrcID {
				t.Errorf("%s: a source reaches only its own slot", r.ID)
			}
		}
		if r.Source == "" || r.Sink == "" || r.Fixture != "wide-n12" {
			t.Errorf("row %+v", r)
		}
	}
	if pos != 24 || len(p.Flows) != 72 {
		t.Errorf("%d positives, %d rows", pos, len(p.Flows))
	}
}
