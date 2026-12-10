package combos

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
}

var markerRE = regexp.MustCompile(`<<(?:hop:([a-z-]+)(?:=([a-z0-9]+))?|def:([a-z0-9]+)=([^>]+))>>`)

var hopNames = map[string]bool{"arg-param": true, "generic-bind": true, "capture": true, "closure-call": true, "dispatch": true,
	"field-store": true, "field-load": true, "elem-store": true, "elem-load": true, "ref-store": true, "ref-load": true, "return-result": true,
	"then-callback": true, "stream-add": true, "stream-event": true, "chan-send": true, "chan-recv": true} // the last five: G18 (SPEC §8)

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
			if !hopNames[name] {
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
	Hops     []Marker // Callee is the display name of the callee, "" on an edge that is not a call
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
			m := Marker{Name: h.Name, Callee: h.Callee, Line: line + shift, Col: len(rep.Replace(l[:h.Col-1])) + 1}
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
