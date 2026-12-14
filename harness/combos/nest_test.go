package combos

import (
	"strings"
	"testing"
)

// nestPlace composes the Go templates of outer and inner (the argument direction, or ret) and places a one-line body.
func nestPlace(t *testing.T, outer, inner string, ret bool) (*Template, *Placed) {
	t.Helper()
	load := LoadTemplate
	if ret {
		load = LoadRetTemplate
	}
	o, err := load(repoRoot, "go", outer)
	if err != nil {
		t.Fatal(err)
	}
	i, err := load(repoRoot, "go", inner)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Nest(o, i, ret)
	if err != nil {
		t.Fatal(err)
	}
	vars := map[string]string{"TYPE": "int", "SOURCE": "source", "PARAM": ParamName, "K": "E", "FUNC": "f__x"}
	body := []string{"sink(" + ParamName + ")"}
	if ret {
		vars["RET"] = ParamName
		body = []string{"_ = " + ParamName}
	}
	p, err := n.Place(vars, body, "")
	if err != nil {
		t.Fatal(err)
	}
	return n, p
}

func hopList(p *Placed) string {
	var ns []string
	for _, h := range p.Hops {
		ns = append(ns, h.Name)
	}
	return strings.Join(ns, ",")
}

func TestNestArgument(t *testing.T) {
	_, p := nestPlace(t, "call", "closure", false)
	want := `func ctxCallE(ctxArg int) {
	ctxSrc := ctxArg
	ctxClIn := func() {
		sink(ctxSrc)
	}
	ctxClIn()
}

func f__x() {
	ctxS := source()
	ctxCallE(ctxS)
}`
	if got := strings.TrimRight(strings.Join(p.Lines, "\n"), "\n"); got != want {
		t.Errorf("call+closure:\n%s\nwant\n%s", got, want)
	}
	if got := hopList(p); got != "arg-param,capture,closure-call" {
		t.Errorf("hops %s: the outer's, then the inner's", got)
	}
	// every marker is where its token starts in the placed text
	for _, h := range p.Hops {
		l := p.Lines[h.Line-1][h.Col-1:]
		if !strings.HasPrefix(l, map[string]string{"arg-param": "ctxCallE(", "capture": "func()", "closure-call": "ctxClIn()"}[h.Name]) {
			t.Errorf("%s at %d:%d is %q", h.Name, h.Line, h.Col, l)
		}
	}
	if c := p.CalleeAt["c"]; !strings.HasPrefix(p.Lines[c.Line-1][c.Col-1:], "ctxCallE(") || c.Callee != "ctxCallE" {
		t.Errorf("callee of the outer: %+v", c)
	}
	if c := p.CalleeAt["ci"]; !strings.HasPrefix(p.Lines[c.Line-1][c.Col-1:], "func()") || c.Callee != "func-lit" {
		t.Errorf("callee of the inner: %+v", c)
	}
}

func TestNestSameContextAndScope(t *testing.T) {
	// the helpers of the inner context are not the outer's; field is the outer whose locals share the scope of the body
	_, p := nestPlace(t, "iface", "iface", false)
	text := strings.Join(p.Lines, "\n")
	for _, w := range []string{"type ctxRunnerE interface", "type ctxRunnerEIn interface", "func (ctxImplEIn) Run(ctxSrc int) {", "ctxRIn.Run(ctxSIn)"} {
		if !strings.Contains(text, w) {
			t.Errorf("iface+iface has no %q:\n%s", w, text)
		}
	}
	if got := hopList(p); got != "arg-param,dispatch,arg-param,dispatch" {
		t.Errorf("hops %s", got)
	}
	_, p = nestPlace(t, "field", "iface", false)
	if text := strings.Join(p.Lines, "\n"); !strings.Contains(text, "ctxSIn := ctxArg") || !strings.Contains(text, "ctxS := source()") {
		t.Errorf("field+iface:\n%s", text)
	}
}

func TestNestReturn(t *testing.T) {
	_, p := nestPlace(t, "call", "closure", true)
	want := `func ctxCallE(ctxArg int) int {
	ctxSrc := ctxArg
	ctxClIn := func() int {
		_ = ctxSrc
		return ctxSrc
	}
	ctxRIn := ctxClIn()
	return ctxRIn
}

func f__x() {
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}`
	if got := strings.TrimRight(strings.Join(p.Lines, "\n"), "\n"); got != want {
		t.Errorf("ret call+closure:\n%s\nwant\n%s", got, want)
	}
	if got := hopList(p); got != "capture,closure-call,return-result,arg-param,return-result" {
		t.Errorf("hops %s: the inner's, then the outer's", got)
	}
	_, p = nestPlace(t, "closure", "field", true)
	if got := hopList(p); got != "arg-param,field-store,field-load,capture,closure-call,return-result" {
		t.Errorf("closure+field hops %s", got)
	}
}

func TestNestContexts(t *testing.T) {
	if n := len(NestPairs()); n != 23 {
		t.Errorf("%d pairs, want 23", n)
	}
	seen := map[string]bool{}
	for _, p := range NestPairs() {
		if seen[p] {
			t.Errorf("pair %s twice", p)
		}
		seen[p] = true
	}
	for lang, want := range map[string]int{"go": 23, "rust": 23, "dart": 23} {
		if got := len(NestContexts(lang)); got != want {
			t.Errorf("%s: %d nest contexts, want %d", lang, got, want)
		}
	}
	fx, err := NestFixtures(repoRoot, "go")
	if err != nil || len(fx) != 10 {
		t.Errorf("go nest fixtures: %d %v", len(fx), err)
	}
}

// A Rust nest names what it makes in snake case (rustc denies the rest), and Dart's probe of the inner function is not kept.
func TestNestRustAndDartNames(t *testing.T) {
	for _, ret := range []bool{false, true} {
		n, err := nestTemplate(repoRoot, "rust", "call+closure", ret)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(n.Text, "ctx_arg") || !strings.Contains(n.Text, "_in") || strings.Contains(n.Text, "ctxArg") || strings.Contains(n.Text, "In") {
			t.Errorf("rust call+closure (ret %v) is not in snake case:\n%s", ret, n.Text)
		}
	}
	// The pairs that declare types: the traits and the structs of the two interfaces have two names, and the generic's two functions too.
	for pair, want := range map[string][]string{
		"iface+iface":     {"trait CtxRunner{K}In ", "trait CtxRunner{K} ", "struct CtxImpl{K}In;", "struct CtxImpl{K};"},
		"generic+generic": {"fn ctx_gen_{k}_in<CtxTIn", "fn ctx_gen_{k}<CtxT:", "ctx_arg"},
	} {
		n, err := nestTemplate(repoRoot, "rust", pair, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(n.Text, w) {
				t.Errorf("rust %s has no %q:\n%s", pair, w, n.Text)
			}
		}
		if got := strings.Count(n.Text, "@@PROBE {FUNC}|"); got != 1 {
			t.Errorf("rust %s has %d probes of {FUNC}, want one", pair, got)
		}
	}
	n, err := nestTemplate(repoRoot, "dart", "iface+iface", false)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(n.Text, "@@PROBE {FUNC}|"); got != 1 {
		t.Errorf("dart iface+iface has %d probes of {FUNC}, want the outer's only:\n%s", got, n.Text)
	}
	if !strings.Contains(n.Text, "CtxRunner{K}In") || !strings.Contains(n.Text, "CtxRunner{K} ") {
		t.Errorf("dart iface+iface: the two interfaces have one name:\n%s", n.Text)
	}
}

func TestNestKAndBaseContexts(t *testing.T) {
	if got := nestK("call+closure"); got != "CallClosure" {
		t.Errorf("nestK = %q", got)
	}
	if got := nestK("call+"); got != "Call" {
		t.Errorf("nestK of an empty name = %q", got)
	}
	for _, lang := range []string{"go", "dart", "rust"} {
		for _, c := range BaseContexts(lang) {
			if IsXmod(c.Name) || IsAsync(c.Name) || IsDyn(c.Name) {
				t.Errorf("%s: base contexts hold %s", lang, c.Name)
			}
		}
	}
}
