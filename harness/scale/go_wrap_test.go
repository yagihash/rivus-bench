package scale

import (
	"go/format"
	"strings"
	"testing"
)

func wrapProgram(t *testing.T, n int, k KnobSet) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "go", Shape: "wrap", N: n, Knobs: k, PerFile: 5, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestWrapKnobs: -levels has its range, only wrap takes it, and wrap takes no knob of wide.
func TestWrapKnobs(t *testing.T) {
	for _, c := range []struct {
		o    Options
		want string
	}{
		{Options{Lang: "go", Shape: "wrap", N: 3, Knobs: KnobSet{"levels": 0}}, "-levels 0: must be from 1 to 1000"},
		{Options{Lang: "go", Shape: "wrap", N: 3, Knobs: KnobSet{"levels": 1001}}, "-levels 1001: must be from 1 to 1000"},
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"levels": 2}}, "-levels 2: only wrap takes it"},
		{Options{Lang: "go", Shape: "wrap", N: 3, Knobs: KnobSet{"fields": 2}}, "-fields 2: only wide takes it"},
		{Options{Lang: "go", Shape: "wrap", N: 3, Pkgs: 2}, "-pkgs 2"},
	} {
		if err := c.o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: got %v, want %q", c.o.Knobs, err, c.want)
		}
	}
}

// TestGoWrapSeries: sweeping -levels moves the functions only, the meta has the knob of this shape only, and the sources are gofmt text.
func TestGoWrapSeries(t *testing.T) {
	for _, l := range []int{1, 5, 10, 20, 40} {
		p := wrapProgram(t, 12, KnobSet{"levels": l})
		c := p.Meta.Counts
		if c.Functions != 2*(3*l+1+2*12) || c.Types != 0 || c.Sources != 24 || c.Sinks != 24 || c.Rows != 32 || c.Slots != 0 {
			t.Errorf("-levels %d: counts %+v", l, c)
		}
		if m := p.Meta; m.Levels != l || m.Fields != 0 || m.Depth != nil || m.Hops != 0 {
			t.Errorf("-levels %d: meta %+v", l, m)
		}
		for _, s := range p.Sources {
			if strings.HasSuffix(s.Name, ".go") {
				if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
					t.Errorf("-levels %d: %s is not gofmt text: %v", l, s.Name, err)
				}
			}
		}
	}
	if m := wideProgram(t, 3, nil).Meta; m.Levels != 0 {
		t.Errorf("wide has no -levels: %+v", m)
	}
}

// TestWrapRows: every third handler is reached by its own source; a dry sink's control is its own unit's source.
func TestWrapRows(t *testing.T) {
	pos := 0
	for _, r := range wrapProgram(t, 12, nil).Flows {
		switch {
		case r.Flow:
			pos++
			if r.SrcID != r.SinkID || WrapKind(r.SinkID) != WrapPass {
				t.Errorf("%s: only a pass handler is reached, by its own source", r.ID)
			}
		case WrapKind(r.SinkID) != WrapPass && r.SrcID != r.SinkID:
			t.Errorf("%s: the control of a dry sink is its own source", r.ID)
		}
		if r.Source == "" || r.Sink == "" || r.Fixture != "wrap-n12" {
			t.Errorf("row %+v", r)
		}
	}
	if pos != 8 {
		t.Errorf("%d positives, want 4 per lane", pos)
	}
}

// TestGoWrapCut: the cut chain has drop at level L/2 and nowhere else, and drop passes the empty request on.
func TestGoWrapCut(t *testing.T) {
	var text string
	for _, s := range wrapProgram(t, 3, KnobSet{"levels": 1}).Sources {
		if s.Name == "wrap.go" {
			text = string(s.Text)
		}
	}
	for _, want := range []string{
		"func drop(next handler) handler {\n\treturn func(int) { next(0) }\n}",
		"func build0(h handler) handler {\n\treturn wrap0(h)\n}",
		"func cbuild0(h handler) handler {\n\treturn drop(h)\n}",
		"func s_drop(next s_handler) s_handler {\n\treturn func(string) { next(\"\") }\n}",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("wrap.go does not have %q:\n%s", want, text)
		}
	}
}
