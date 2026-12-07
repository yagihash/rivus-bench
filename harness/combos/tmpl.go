package combos

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A context template (templates/<lang>/combos/<ctx>.tmpl, docs/G13-PLAN.md §2.2, §3.2) is the text of the context's
// shape. It has the placeholders {TYPE} (the value type), {PARAM} (the parameter the body reads: the argument's
// name), {BODY} (the body lines) and markers <<hop:NAME>> that the generator replaces by nothing and records the
// position of (NAME is an edge of §3.2: arg-param, generic-bind, capture, closure-call, field-store, field-load,
// elem-store, elem-load, ref-store, ref-load, dispatch).
type Template struct {
	Ctx  string
	Text string   // the text with the markers removed
	Hops []Marker // in the order of the text
}

// Marker is a hop position in Template.Text.
type Marker struct {
	Name      string
	Line, Col int // 1-based, in Text
}

var markerRE = regexp.MustCompile(`<<hop:([a-z-]+)>>`)

var hopNames = map[string]bool{"arg-param": true, "generic-bind": true, "capture": true, "closure-call": true, "dispatch": true,
	"field-store": true, "field-load": true, "elem-store": true, "elem-load": true, "ref-store": true, "ref-load": true}

// LoadTemplate reads templates/<lang>/combos/<ctx>.tmpl.
func LoadTemplate(root, lang, ctx string) (*Template, error) {
	path := filepath.Join(root, "templates", lang, "combos", ctx+".tmpl")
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
			name := line[m[2]:m[3]]
			if !hopNames[name] {
				return nil, fmt.Errorf("%s:%d: unknown hop %q", path, i+1, name)
			}
			b.WriteString(line[last:m[0]])
			t.Hops = append(t.Hops, Marker{Name: name, Line: i + 1, Col: b.Len() + 1})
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
// copy in the language's syntax (copy is that declaration line, put before the body).
func (t *Template) Render(typ, param string, body []string, copy string) string {
	text := strings.NewReplacer("{TYPE}", typ, "{PARAM}", param).Replace(t.Text)
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if i := strings.Index(l, "{BODY}"); i >= 0 {
			indent := l[:i]
			if copy != "" {
				lines = append(lines, indent+copy)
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
