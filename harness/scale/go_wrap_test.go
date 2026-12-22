package scale

import (
	"go/format"
	"os/exec"
	"strings"
	"testing"
)

func wrapProgram(t *testing.T, n int, k KnobSet) Program {
	t.Helper()
	return wrapArgProgram(t, n, k, "")
}

func wrapArgProgram(t *testing.T, n int, k KnobSet, arg string) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "go", Shape: "wrap", N: n, Knobs: k, WrapArg: arg, PerFile: 5, Root: repoRoot(t)})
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
		{Options{Lang: "go", Shape: "wide", N: 3, Knobs: KnobSet{"levels": 2}}, "-levels 2: only wrap (with or without -wrap-arg wide) takes it"},
		{Options{Lang: "go", Shape: "wrap", N: 3, Knobs: KnobSet{"fields": 2}}, "-fields 2: only wide or wrap -wrap-arg wide or ctxscc takes it"},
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
		if c.Functions != 2*(3*l+1+2*12) || c.Types != 2 || c.Sources != 24 || c.Sinks != 24 || c.Rows != 32 || c.Slots != 0 {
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

// TestWrapArgKnobs: -wrap-arg is of wrap only, and only with wide does wrap take the knobs of the wide value, with their caps.
func TestWrapArgKnobs(t *testing.T) {
	wrap := func(arg string, k KnobSet) Options {
		return Options{Lang: "go", Shape: "wrap", N: 3, WrapArg: arg, Knobs: k}
	}
	for _, c := range []struct {
		o    Options
		want string
	}{
		{wrap("both", nil), `-wrap-arg "both": lane or wide`},
		{Options{Lang: "go", Shape: "wide", N: 3, WrapArg: "wide"}, "-wrap-arg wide: only wrap takes it"},
		{Options{Lang: "go", Shape: "chain", N: 3, WrapArg: "lane"}, "-wrap-arg lane: only wrap takes it"},
		{wrap("lane", KnobSet{"hops": 2}), "-hops 2: only wide or wrap -wrap-arg wide takes it"},
		{wrap("wide", KnobSet{"fields": 1}), "-fields 1: must be from 2 to 256"},
		{wrap("wide", KnobSet{"fields": 256, "nest": 40}), "slots, at most 8192"},
		{wrap("wide", KnobSet{"filled": 24}), "-filled 24: must be less than the 24 slots"},
	} {
		if err := c.o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: got %v, want %q", c.o, err, c.want)
		}
	}
	if err := wrap("wide", KnobSet{"levels": 2, "fields": 2, "nest": 1, "hops": 1, "rebuild": 1, "filled": 2}).Validate(); err != nil {
		t.Error(err)
	}
}

// TestGoWrapWide: the overlap has the rows of wrap and the counts of wrap plus those of the wide value; lane is the same as no option.
func TestGoWrapWide(t *testing.T) {
	k := KnobSet{"levels": 3, "fields": 3, "nest": 1, "hops": 2, "rebuild": 1, "filled": 2}
	p, plain := wrapArgProgram(t, 12, k, "wide"), wrapProgram(t, 12, KnobSet{"levels": 3})
	ws := wideSize(k)
	c, w := p.Meta.Counts, plain.Meta.Counts
	if c.Functions != w.Functions+2*ws.Funcs() || c.Types != w.Types+2*ws.Types() || c.Slots != ws.Slots() ||
		c.Sources != w.Sources || c.Sinks != w.Sinks || c.Rows != w.Rows {
		t.Errorf("counts %+v, wrap %+v", c, w)
	}
	for i, r := range p.Flows {
		if q := plain.Flows[i]; r.ID != q.ID || r.Flow != q.Flow || r.Func != q.Func {
			t.Errorf("row %+v, wrap %+v", r, q)
		}
	}
	if m := p.Meta; m.WrapArg != "wide" || m.Levels != 3 || m.Fields != 3 || *m.Depth != 1 || m.Hops != 2 || m.Rebuild != 1 || m.Filled != 2 {
		t.Errorf("meta %+v", m)
	}
	text := map[string]string{}
	for _, s := range p.Sources {
		text[s.Name] = string(s.Text)
		if strings.HasSuffix(s.Name, ".go") {
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not gofmt text: %v", s.Name, err)
			}
		}
	}
	for name, want := range map[string]string{
		"u0000.go": "func h1(w *W0) {\n\tsink(1, get_3(w))\n}\n\nfunc u1() {\n\tv := source(1)\n\tw := set_1(new_wide(), v)\n\tw = set_2(w, v)\n\tbuild0(h1)(w)\n}\n",
		"wrap.go":  "return func(*W0) { next(new_wide()) }",
		"wide.go":  "func hop1(w *W0) *W0 { return w }",
	} {
		if !strings.Contains(text[name], want) {
			t.Errorf("%s does not have %q:\n%s", name, want, text[name])
		}
	}
	if want := "func h2(w *W0) {\n\tw = rebuild0(w)\n\tw = hop0(w)\n\tsink(2, get_2(w))\n}"; !strings.Contains(text["u0000.go"], want) {
		t.Errorf("u0000.go does not have %q:\n%s", want, text["u0000.go"])
	}
	lane := wrapArgProgram(t, 12, nil, "lane")
	if !Same(lane, wrapProgram(t, 12, nil)) || lane.Meta.WrapArg != "" {
		t.Errorf("-wrap-arg lane is not the default: %+v", lane.Meta)
	}
}

// TestWrapWideOtherLangs: the Dart and Rust overlap have the counts and rows of the Go one, fill both slots and cut with a new request.
func TestWrapWideOtherLangs(t *testing.T) {
	k := KnobSet{"levels": 3, "fields": 3, "nest": 1, "hops": 2, "rebuild": 1, "filled": 2}
	o := Options{N: 12, PerFile: 5, Knobs: k, WrapArg: "wide"}
	g := wrapArgProgram(t, 12, k, "wide")
	for lang, c := range map[string]struct {
		p     Program
		wants map[string]string
	}{
		"dart": {dartShape(t, "wrap", o), map[string]string{
			"u0000.dart": "w = set_1(new_wide(), v);\n  w = set_2(w, v);\n  build0(h1)(w);",
			"wrap.dart":  "return (W0 r) {\n    next(new_wide());",
		}},
		"rust": {rustWrapProgram(t, o), map[string]string{
			"u0000.rs": "let w = set_1(new_wide(), v);\n    let w = set_2(w, v);\n    build0(Box::new(h1))(w);",
			"wrap.rs":  "Box::new(move |_: W0| {\n        next(new_wide());",
		}},
	} {
		pc, gc := c.p.Meta.Counts, g.Meta.Counts
		if pc.Functions != gc.Functions || pc.Types != gc.Types || pc.Slots != gc.Slots || pc.Rows != gc.Rows || c.p.Meta.WrapArg != "wide" {
			t.Errorf("%s: counts %+v, Go %+v, meta %+v", lang, pc, gc, c.p.Meta)
		}
		for i, r := range c.p.Flows {
			if q := g.Flows[i]; r.ID != q.ID || r.Flow != q.Flow || r.Func != q.Func {
				t.Errorf("%s: row %+v, Go %+v", lang, r, q)
			}
		}
		for name, want := range c.wants {
			if got := srcText(c.p, name); !strings.Contains(got, want) {
				t.Errorf("%s: %s does not have %q:\n%s", lang, name, want, got)
			}
		}
	}
}

// TestWrapWideRebuildFilledCheck: the overlap with -rebuild and -filled above their defaults passes check-scale. The Dart case is
// TestDartWrapWideRebuildFilledCheck, so that the `-run Dart` of scripts/ci/dart.sh picks it.
func TestWrapWideRebuildFilledCheck(t *testing.T) {
	for _, c := range []struct{ lang, tool string }{{"go", "go"}, {"rust", "rustc"}} {
		t.Run(c.lang, func(t *testing.T) {
			if c.lang == "rust" {
				rustEnvOK(t)
			}
			checkWrapWideRebuildFilled(t, c.lang, c.tool)
		})
	}
}

func checkWrapWideRebuildFilled(t *testing.T, lang, tool string) {
	t.Helper()
	if _, err := exec.LookPath(tool); err != nil {
		t.Skipf("%s is not on PATH", tool)
	}
	p, err := GenerateChecked(Options{Lang: lang, Shape: "wrap", WrapArg: "wide", N: 3,
		Knobs: KnobSet{"rebuild": 1, "filled": 2}, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := WriteDir(dir, p); err != nil {
		t.Fatal(err)
	}
	if err := CheckDir(dir); err != nil {
		t.Error(err)
	}
}
