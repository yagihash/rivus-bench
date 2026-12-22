package scale

import (
	"encoding/json"
	"go/format"
	"path/filepath"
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
		{Options{Lang: "go", Shape: "chain", N: 3, Knobs: KnobSet{"hops": 2}}, "-hops 2: only wide or wrap -wrap-arg wide takes it"},
		{Options{Lang: "go", Shape: "wide", N: 3, Pkgs: 2}, "-pkgs 2"},
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"rebuild": 65}}, "-rebuild 65: must be from 0 to 64"},
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"filled": 0}}, "-filled 0: must be from 1"},
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"filled": 24}}, "-filled 24: must be less than the 24 slots"},
		{Options{Lang: "go", Shape: "chain", N: 3, Knobs: KnobSet{"rebuild": 1}}, "-rebuild 1: only wide or wrap -wrap-arg wide takes it"},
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
		{"rebuild", []int{1, 2, 4, 8}, 0, 0},
		{"filled", []int{1, 2, 4, 8}, 0, 0},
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

// TestGoWideRebuildFilled: the caller writes its one source into p..p+K-1, the dry sink reads p+K, and the rebuild functions copy
// every field in turn before the hops. The meta keys are there only off the defaults.
func TestGoWideRebuildFilled(t *testing.T) {
	p := wideProgram(t, 3, KnobSet{"fields": 2, "nest": 1, "hops": 1, "rebuild": 2, "filled": 3})
	text := map[string]string{}
	for _, s := range p.Sources {
		text[s.Name] = string(s.Text)
	}
	for name, want := range map[string]string{
		"u0000.go": "\tv := source(2)\n\tw := set_2(new_wide(), v)\n\tw = set_3(w, v)\n\tw = set_0(w, v)\n\tw = rebuild0(w)\n\tw = hop0(w)\n\tsink(4, get_2(w))\n\tsink(5, get_1(w))\n",
		"wide.go":  "func rebuild0(w *W0) *W0 {\n\tw1 := w.next\n\tn1 := &W1{}\n\tn1.a0 = w1.a0\n\tn1.a1 = w1.a1\n\tn0 := &W0{next: n1}\n\tn0.a0 = w.a0\n\tn0.a1 = w.a1\n\treturn rebuild1(n0)\n}\n",
	} {
		if !strings.Contains(text[name], want) {
			t.Errorf("%s does not have %q:\n%s", name, want, text[name])
		}
	}
	if m := p.Meta; m.Rebuild != 2 || m.Filled != 3 || m.Counts.Functions != 2*(3+2*4+2+1+1) {
		t.Errorf("meta %+v", m)
	}
	if m := wideProgram(t, 3, KnobSet{"rebuild": 0, "filled": 1}).Meta; m.Rebuild != 0 || m.Filled != 0 {
		t.Errorf("defaults are not written: %+v", m)
	}
}

// sameWideCounts checks that another language's program has the counts of the Go one; files and lines differ by language.
func sameWideCounts(t *testing.T, got, goProg Program) {
	t.Helper()
	g, w := got.Meta.Counts, goProg.Meta.Counts
	g.Files, g.Lines, w.Files, w.Lines = 0, 0, 0, 0
	if g != w {
		t.Errorf("counts: %+v, go %+v", g, w)
	}
}

// TestGoWideDeepAndBroad: at the largest -nest and at the largest -fields the long getters are still gofmt text, and the program builds
// and keeps its truth.
func TestGoWideDeepAndBroad(t *testing.T) {
	for _, k := range []KnobSet{{"nest": 64, "fields": 2}, {"nest": 14}, {"fields": 256}} {
		p := wideProgram(t, 3, k)
		for _, s := range p.Sources {
			if strings.HasSuffix(s.Name, ".go") {
				if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
					t.Errorf("%v: %s is not gofmt text: %v", k, s.Name, err)
				}
			}
		}
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Errorf("%v: %v", k, err)
		}
	}
}

// TestKnobProduct: -n times -filled is capped, alone and with wrap, and the message names both knobs.
func TestKnobProduct(t *testing.T) {
	for _, o := range []Options{
		{Lang: "go", Shape: "wide", N: MaxN, Knobs: KnobSet{"filled": 9}},
		{Lang: "go", Shape: "wrap", WrapArg: "wide", N: 101, Knobs: KnobSet{"filled": 8000, "fields": 256, "nest": 31}},
	} {
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), "-n times -filled") {
			t.Errorf("-n %d %v: got %v", o.N, o.Knobs, err)
		}
	}
	if err := (Options{Lang: "go", Shape: "wide", N: MaxN, Knobs: KnobSet{"filled": 8}}).Validate(); err != nil {
		t.Errorf("the cap itself is allowed: %v", err)
	}
}

// TestKnobMetaKeys: meta.json has the keys of the knobs the shape (or form) takes, and of no other knob.
func TestKnobMetaKeys(t *testing.T) {
	metaKey := map[string]string{"nest": "depth", "per-func": "per_func"} // the other knobs are written under their flag; recvswap's -depth shares that key
	for _, o := range []Options{{Shape: "chain"}, {Shape: "wide"}, {Shape: "wrap"}, {Shape: "wrap", WrapArg: "wide"}} {
		o.Lang, o.N, o.Root = "go", 3, repoRoot(t)
		takes := map[string]bool{}
		for _, k := range KnobsOf(o.form()) {
			takes[k.Flag] = true
			if o.Knobs == nil {
				o.Knobs = KnobSet{}
			}
			o.Knobs[k.Flag] = k.Def
			if k.Flag == "rebuild" || k.Flag == "filled" {
				o.Knobs[k.Flag] = 2 // their keys are left out at the default
			}
		}
		p, err := Generate(o)
		if err != nil {
			t.Fatal(err)
		}
		var keys map[string]any
		if err := json.Unmarshal(MetaJSON(p.Meta), &keys); err != nil {
			t.Fatal(err)
		}
		want := map[string]bool{} // by meta key: true when a knob the shape takes writes it
		for _, k := range Knobs {
			name := k.Flag
			if m, ok := metaKey[name]; ok {
				name = m
			}
			want[name] = want[name] || takes[k.Flag]
		}
		for name, w := range want {
			if _, ok := keys[name]; ok != w {
				t.Errorf("%s: key %q present %v, want %v", o.form(), name, ok, w)
			}
		}
	}
}
