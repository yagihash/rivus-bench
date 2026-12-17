package combos

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// A context template (templates/<lang>/combos/<ctx>.tmpl) is the text of the context's
// shape. It has the placeholders {TYPE} (the value type), {PARAM} (the parameter the body reads: the argument's
// name), {BODY} (the body lines) and markers <<hop:NAME>> that the generator replaces by nothing and records the
// position of (NAME is an edge of §3.2: arg-param, generic-bind, capture, closure-call, field-store, field-load,
// elem-store, elem-load, ref-store, ref-load, dispatch).
//
// A hop that is a call names the callee it calls: <<hop:arg-param=c>> refers to the definition <<def:c=ctxCall{K}>>, which
// marks the position of the callee's name (the text after = is the callee's display name, with the placeholders). {K} is
// the role of the representative (E, I or C), {FUNC} the variant function's name.
type Template struct {
	Ctx  string
	Text string   // the text with the markers removed
	Hops []Marker // in the order of the text
	Defs []Marker // the callee definitions, in the order of the text
}

// Marker is a hop (or a callee definition) position in Template.Text.
type Marker struct {
	Name      string // the edge; the label of a definition
	Callee    string // a hop: the label of the definition it calls; a definition: the callee's display name
	Line, Col int    // 1-based, in Text
	Rank      int    // a hop of a nested template (Nest): its place in the order of the hops, from 1; 0 on every other one, which keeps the text order
}

var markerRE = regexp.MustCompile(`<<(?:hop:([a-z-]+)(?:=([a-z0-9]+))?|def:([a-z0-9]+)=([^>]+))>>`)

// HopEdges is the closed set of the edges a hop marker may name (docs/SPEC.md §8); programs.Edges is the part of it that a program layer uses.
var HopEdges = []string{"arg-param", "generic-bind", "capture", "closure-call", "dispatch",
	"field-store", "field-load", "elem-store", "elem-load", "ref-store", "ref-load", "return-result",
	"then-callback", "stream-add", "stream-event", "chan-send", "chan-recv", // the five before the last: G18 (SPEC §8)
	"static-dispatch", // G23: the call through a trait bound or `impl Trait`, which the compiler resolves (Rust)
	"unwind"}          // TRY-a: the function that the unwind of a try context runs (a deferred handler or cleanup in Go); not a step of the value

// LoadTemplate reads templates/<lang>/combos/<ctx>.tmpl.
func LoadTemplate(root, lang, ctx string) (*Template, error) {
	return loadTemplate(filepath.Join(root, "templates", lang, "combos", ctx+".tmpl"), ctx)
}

// LoadRetTemplate reads templates/<lang>/combos/ret/<ctx>.tmpl: it has {BODY} (the rewritten body) and {RET}
// (the result expression), and may use the hop return-result.
func LoadRetTemplate(root, lang, ctx string) (*Template, error) {
	t, err := loadTemplate(filepath.Join(root, "templates", lang, "combos", "ret", ctx+".tmpl"), ctx)
	if err == nil && !strings.Contains(t.Text, "{RET}") {
		return nil, fmt.Errorf("templates/%s/combos/ret/%s.tmpl: no {RET}", lang, ctx)
	}
	return t, err
}

// AsyncTemplatePath is templates/<lang>/combos/async/<ctx>.tmpl (the argument direction) or <ctx>.ret.tmpl (the return direction, G18).
func AsyncTemplatePath(root, lang, ctx string, ret bool) string {
	return TreeTemplatePath(root, lang, TreeAsync, ctx, ret)
}

// TreeTemplatePath is the template of a context of a two-direction tree (TreeAsync, TreeDyn): templates/<lang>/combos/<tree>/<ctx>.tmpl, or
// <ctx>.ret.tmpl for the return direction.
func TreeTemplatePath(root, lang, tree, ctx string, ret bool) string {
	if ret {
		ctx += ".ret"
	}
	return filepath.Join(root, "templates", lang, "combos", tree, ctx+".tmpl")
}

// LoadAsyncTemplate reads the template of an async context (G18); the return one has {RET} as the ret templates have, and the hops of
// the async edges (SPEC §8). The caller asks only for a context of AsyncContexts(lang).
func LoadAsyncTemplate(root, lang, ctx string, ret bool) (*Template, error) {
	return LoadTreeTemplate(root, lang, TreeAsync, ctx, ret)
}

// LoadTreeTemplate is LoadAsyncTemplate for either tree (G22 has the dyn one). The caller asks only for a context of TreeContexts(tree, lang).
func LoadTreeTemplate(root, lang, tree, ctx string, ret bool) (*Template, error) {
	if !slices.Contains(TreeContexts(tree, lang), ctx) {
		return nil, fmt.Errorf("%s is not a %s context of %s", ctx, tree, lang)
	}
	p := TreeTemplatePath(root, lang, tree, ctx, ret)
	t, err := loadTemplate(p, ctx)
	if err == nil && ret && !strings.Contains(t.Text, "{RET}") {
		return nil, fmt.Errorf("%s: no {RET}", TreeTemplatePath("", lang, tree, ctx, ret))
	}
	return t, err
}

func loadTemplate(path, ctx string) (*Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	t := &Template{Ctx: ctx}
	var out []string
	for i, line := range strings.Split(string(data), "\n") {
		var b strings.Builder
		last := 0
		for _, m := range markerRE.FindAllStringSubmatchIndex(line, -1) {
			b.WriteString(line[last:m[0]])
			if m[6] >= 0 {
				t.Defs = append(t.Defs, Marker{Name: line[m[6]:m[7]], Callee: line[m[8]:m[9]], Line: i + 1, Col: b.Len() + 1})
				last = m[1]
				continue
			}
			name := line[m[2]:m[3]]
			if !slices.Contains(HopEdges, name) {
				return nil, fmt.Errorf("%s:%d: unknown hop %q", path, i+1, name)
			}
			h := Marker{Name: name, Line: i + 1, Col: b.Len() + 1}
			if m[4] >= 0 {
				h.Callee = line[m[4]:m[5]]
			}
			t.Hops = append(t.Hops, h)
			last = m[1]
		}
		b.WriteString(line[last:])
		out = append(out, b.String())
	}
	t.Text = strings.Join(out, "\n")
	if !strings.Contains(t.Text, "{BODY}") {
		return nil, fmt.Errorf("%s: no {BODY}", path)
	}
	return t, nil
}

// Render fills the template: {TYPE}, {PARAM} and {BODY}, the body's lines indented as the {BODY} line is. When the body
// assigns to the parameter, a copy `<param> := <PARAM>` is NOT added here: Assigns tells the caller, who declares the
// copy in the language's syntax (decl is that declaration line, put before the body).
func (t *Template) Render(typ, param string, body []string, decl string) string {
	text := strings.NewReplacer("{TYPE}", typ, "{PARAM}", param).Replace(t.Text)
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if i := strings.Index(l, "{BODY}"); i >= 0 {
			indent := l[:i]
			if decl != "" {
				lines = append(lines, indent+decl)
			}
			for _, b := range body {
				lines = append(lines, indent+b)
			}
			continue
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

// Assigns tells whether the body assigns to the name (name = , name += , name++, ...): the generator then copies the
// parameter to a local of that name (§1.2).
func Assigns(body []string, name string) bool {
	re := regexp.MustCompile(`(^|[^\w.])` + regexp.QuoteMeta(name) + `\s*(=[^=]|[-+*/%&|^]=|<<=|>>=|\+\+|--|:=)`)
	for _, l := range body {
		if re.MatchString(l) {
			return true
		}
	}
	return false
}

// Placed is a rendered context: its lines, where the body starts, and the marker positions (1-based line and column in Lines).
type Placed struct {
	Lines    []string
	BodyLine int      // the 0-based index in Lines of the first line of the body
	Hops     []Marker // in rank order (Marker.Rank), then in the order of the text; Callee is the display name of the callee, "" on an edge that is not a call
	CalleeAt map[string]Marker
}

// Place fills the template: the placeholders in vars ({TYPE}, {PARAM}, {K}, {FUNC}), the body at {BODY} (indented as that line is,
// with decl first when it is not empty), and records where each marker is in the result.
func (t *Template) Place(vars map[string]string, body []string, decl string) (*Placed, error) {
	pairs := []string{}
	for k, v := range vars {
		pairs = append(pairs, "{"+k+"}", v)
	}
	rep := strings.NewReplacer(pairs...)
	p := &Placed{BodyLine: -1, CalleeAt: map[string]Marker{}}
	shift := 0 // lines the body added before the current template line
	for i, l := range strings.Split(t.Text, "\n") {
		line := i + 1
		for _, h := range append(append([]Marker{}, t.Hops...), t.Defs...) {
			if h.Line != line {
				continue
			}
			m := Marker{Name: h.Name, Callee: h.Callee, Rank: h.Rank, Line: line + shift, Col: len(rep.Replace(l[:h.Col-1])) + 1}
			if isDef(t, h) {
				m.Callee = rep.Replace(h.Callee)
				p.CalleeAt[h.Name] = m
			} else {
				p.Hops = append(p.Hops, m)
			}
		}
		if j := strings.Index(l, "{BODY}"); j >= 0 {
			if p.BodyLine >= 0 {
				return nil, fmt.Errorf("%s: two {BODY}", t.Ctx)
			}
			p.BodyLine = len(p.Lines)
			indent := rep.Replace(l[:j])
			var add []string
			if decl != "" {
				add = append(add, indent+decl)
			}
			for _, b := range body {
				add = append(add, indent+b)
			}
			p.Lines = append(p.Lines, add...)
			shift += len(add) - 1
			continue
		}
		p.Lines = append(p.Lines, rep.Replace(l))
	}
	sort.SliceStable(p.Hops, func(i, j int) bool { return p.Hops[i].Rank < p.Hops[j].Rank })
	return p, nil
}

func isDef(t *Template, m Marker) bool {
	for _, d := range t.Defs {
		if d == m {
			return true
		}
	}
	return false
}

// NestParam is the name of the outer context's parameter in a nested template: the inner context reads its source from it.
const NestParam = "ctxArg"

// nestTag ends every name of the inner context that a template makes (everything that starts with ctx), so that the inner context's types,
// helpers and locals do not meet the outer one's: ctxCallE becomes ctxCallEIn.
const nestTag = "In"

const (
	nestParamSnake = "ctx_arg"
	nestTagSnake   = "_in"
)

var freshRE = regexp.MustCompile(`\b[Cc]tx\w*(?:\{[Kk]\})?`)

// A snake-case language (Rust, whose compiler denies a name that is not) gets nestTagSnake after a name that starts with ctx, and
// nestParamSnake as the parameter.
func fresh(s string, snake bool) string {
	return freshRE.ReplaceAllStringFunc(s, func(m string) string {
		if snake && strings.HasPrefix(m, "ctx") {
			return m + nestTagSnake
		}
		return m + nestTag
	})
}

var sinkLineRE = regexp.MustCompile(`^\s*sink\((.+?)\);?\s*$`)

// tline is a line of a template with the markers on it (the columns are 1-based in s); def tells a definition from a hop.
type tline struct {
	s  string
	ms []tmark
}

type tmark struct {
	Marker
	def bool
}

// explode cuts a template into lines. The hops of a nested template get their Rank from the order of the template's own hops (off + the
// place in it), which is the text order, or with ret the order of retHopOrder (the order of its return direction).
func explode(t *Template, off int, ret bool) []tline {
	ls := strings.Split(t.Text, "\n")
	out := make([]tline, len(ls))
	for i, l := range ls {
		out[i].s = l
	}
	order := make([]int, len(t.Hops))
	for i := range order {
		order[i] = i
	}
	if ret {
		rank := func(i int) int { return slices.Index(retHopOrder[t.Ctx], t.Hops[i].Name) }
		sort.SliceStable(order, func(a, b int) bool { return rank(order[a]) < rank(order[b]) })
	}
	for pos, i := range order {
		h := t.Hops[i]
		h.Rank = off + pos + 1
		out[h.Line-1].ms = append(out[h.Line-1].ms, tmark{Marker: h})
	}
	for _, d := range t.Defs {
		out[d.Line-1].ms = append(out[d.Line-1].ms, tmark{Marker: d, def: true})
	}
	return out
}

// mapLine rewrites the text of a line with f and moves its markers with it: f must give a prefix of a line the text it gives for the whole.
func mapLine(l tline, f func(string) string) tline {
	out := tline{s: f(l.s)}
	for _, m := range l.ms {
		m.Col = len(f(l.s[:m.Col-1])) + 1
		out.ms = append(out.ms, m)
	}
	return out
}

func indentOf(s string) string { return s[:len(s)-len(strings.TrimLeft(s, " \t"))] }

// Nest composes a nested context (G23): the template of inner goes into the {BODY} of outer's. The body of inner's {FUNC} function, which
// is inner's call of its own shape, becomes the body of outer's; the rest of inner (its types and helper functions, with the real {BODY}) is
// put before outer. Inner reads its source from outer's parameter (NestParam), and its names get nestTag, so that no name is twice. The result
// has one {BODY} and one {FUNC} (outer's), and the hops of outer, then of inner; with ret, of inner and then outer's, each in the order of
// retHopOrder. With ret the sink call that ends inner's {FUNC} is not kept: the value it gets is outer's {RET}, so that the one sink of
// the placed text is outer's, in the caller.
func Nest(outer, inner *Template, ret bool) (*Template, error) {
	return nestIn(false, outer, inner, ret)
}

// nestIn is Nest in the naming of the language: snake is true for Rust.
func nestIn(snake bool, outer, inner *Template, ret bool) (*Template, error) {
	param := NestParam
	if snake {
		param = nestParamSnake
	}
	name := outer.Ctx + "+" + inner.Ctx
	offO, offI := 0, len(outer.Hops)
	if ret {
		offO, offI = len(inner.Hops), 0
	}
	ol, il := explode(outer, offO, ret), explode(inner, offI, ret)
	fi := slices.IndexFunc(il, func(l tline) bool { return strings.Contains(l.s, "{FUNC}") })
	if fi < 0 {
		return nil, fmt.Errorf("%s: the inner template has no {FUNC}", name)
	}
	end := slices.IndexFunc(il[fi+1:], func(l tline) bool { return l.s == indentOf(il[fi].s)+"}" }) + fi + 1
	if end <= fi {
		return nil, fmt.Errorf("%s: the {FUNC} function of the inner template does not end in a line %q", name, indentOf(il[fi].s)+"}")
	}
	body := slices.DeleteFunc(slices.Clone(il[fi+1:end]), func(l tline) bool { // the probe of the inner {FUNC}: its function is not there any more, outer's is the one probed
		return strings.HasPrefix(strings.TrimSpace(l.s), "@@PROBE {FUNC}|")
	})
	rest := append(append([]tline{}, il[:fi]...), il[end+1:]...)
	ret2 := ""
	if ret {
		last := -1
		for i, l := range body {
			if m := sinkLineRE.FindStringSubmatch(l.s); m != nil {
				if last >= 0 {
					return nil, fmt.Errorf("%s: two sink calls in the inner template", name)
				}
				last, ret2 = i, fresh(m[1], snake)
			}
		}
		if last < 0 {
			return nil, fmt.Errorf("%s: no sink call in the inner template", name)
		}
		body = slices.Delete(slices.Clone(body), last, last+1)
	}
	inFresh := func(l tline) tline {
		l = mapLine(l, func(s string) string { return strings.ReplaceAll(fresh(s, snake), "{SOURCE}()", param) })
		for i := range l.ms {
			m := &l.ms[i]
			if m.def {
				m.Name, m.Callee = m.Name+"i", fresh(m.Callee, snake)
			} else if m.Callee != "" {
				m.Callee += "i"
			}
		}
		return l
	}
	bi := slices.IndexFunc(ol, func(l tline) bool { return strings.TrimSpace(l.s) == "{BODY}" })
	if bi < 0 {
		return nil, fmt.Errorf("%s: the outer template has no {BODY} line", name)
	}
	pad := indentOf(ol[bi].s)
	first := slices.IndexFunc(body, func(l tline) bool { return strings.TrimSpace(l.s) != "" })
	if first < 0 {
		return nil, fmt.Errorf("%s: the {FUNC} function of the inner template is empty", name)
	}
	strip := indentOf(body[first].s)
	var lines []tline
	for _, l := range rest {
		lines = append(lines, inFresh(l))
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1].s) == "" {
		lines = lines[:len(lines)-1]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[0].s) == "" {
		lines = lines[1:]
	}
	if len(lines) > 0 {
		lines = append(lines, tline{})
	}
	for i, l := range ol {
		if i != bi {
			lines = append(lines, mapLine(l, func(s string) string {
				s = strings.ReplaceAll(s, "{PARAM}", param)
				if ret { // without ret, {RET} is not a value: Dart's templates have the return type there
					s = strings.ReplaceAll(s, "{RET}", ret2)
				}
				return s
			}))
			continue
		}
		for _, b := range body {
			b = inFresh(b)
			b = mapLine(b, func(s string) string { return pad + strings.TrimPrefix(s, strip) })
			lines = append(lines, b)
		}
	}
	t := &Template{Ctx: name}
	var text []string
	for i, l := range lines {
		text = append(text, l.s)
		for _, m := range l.ms {
			m.Line = i + 1
			if m.def {
				t.Defs = append(t.Defs, m.Marker)
			} else {
				t.Hops = append(t.Hops, m.Marker)
			}
		}
	}
	t.Text = strings.Join(text, "\n")
	if n := strings.Count(t.Text, "{BODY}"); n != 1 {
		return nil, fmt.Errorf("%s: %d {BODY} in the composed template", name, n)
	}
	return t, nil
}
