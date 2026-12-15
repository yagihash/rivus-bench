// Command gen is the code generator of the Go fixtures of the codegen set (G29). A fixture's hand-written file names it in a go:generate line,
//
//	//go:generate go run ../../gen -shape=accessor -as=method -type=CellInt,CellString
//
// and `go generate` writes <file>_gen.go next to it ($GOFILE is fixture.go, the output fixture_gen.go). It reads the hand-written file with go/parser,
// takes each named struct type and writes code for it:
//
//	-shape  what is generated: passthru (a function that returns its argument), call (it calls the hand-written hook on<Type>, or the
//	        method on), dispatch (a switch on the name of a field, or a mock of an interface that returns the values set on it), table (the
//	        name table of the constants of an enum type, and its index, as stringer writes it), accessor (a getter for each field), copy (Dup, or a WithX for each field), format (a string of the first field), encode
//	        (a map of the fields by name) and decode (the fields from such a map)
//	-as     func (a function <Type><Name> that takes the value) or method (a method of <Type>); the accessor method is the nil-checking GetX
//	        of a protobuf message
//
// encode writes each field with fmt.Sprint and decode (and the hand-written code that reads a formatted value back) reads it with fmt.Sscan, which
// stops at the first space: that is right for the values of the fixtures (numbers and `src<n>`), which have none.
//
// The output has the entry probes (rt.P) that every committed fixture has, which the take reads the calls from; they are put in by
// harness/gen as they are in the other fixtures, so that the generated file is what the harness commits.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

	"github.com/yagihash/rivus-bench/harness/gen"
)

type field struct{ Name, Up, Type string }

// data is what a template sees: the type, its fields (the methods of an interface), the type of the first field (the value that goes
// in and comes out), and for a type with constants (an enum) the names of the constants joined, with the index of each in them.
type data struct {
	Type, Elem string
	Fields     []field
	Names      string
	Index      []int
}

// templates are the generated code, by shape/as. Each starts with the blank line that separates it from the code above.
var templates = map[string]string{
	"passthru/func": `
func {{.Type}}Thru(v {{.Elem}}) {{.Elem}} {
	return v
}
`,
	"passthru/method": `
func (c {{.Type}}) Thru(v {{.Elem}}) {{.Elem}} {
	return v
}
`,
	"call/func": `
func {{.Type}}Call(v {{.Elem}}) {{.Elem}} {
	return on{{.Type}}(v)
}
`,
	"call/method": `
func (c {{.Type}}) Call(v {{.Elem}}) {{.Elem}} {
	return c.on(v)
}
`,
	"accessor/func": `{{range .Fields}}
func {{$.Type}}Get{{.Up}}(c *{{$.Type}}) {{.Type}} {
	return c.{{.Name}}
}
{{end}}`,
	"accessor/method": `{{range .Fields}}
func (c *{{$.Type}}) Get{{.Up}}() {{.Type}} {
	if c == nil {
		var zero {{.Type}}
		return zero
	}
	return c.{{.Name}}
}
{{end}}`,
	"copy/func": `
func {{.Type}}Dup(c {{.Type}}) {{.Type}} {
	return {{.Type}}{ {{- range $i, $f := .Fields}}{{if $i}}, {{end}}{{$f.Name}}: c.{{$f.Name}}{{end -}} }
}
`,
	"format/func": `{{$f := index .Fields 0}}
func {{.Type}}Format(c {{.Type}}) string {
	return fmt.Sprintf("{{$f.Name}}=%v", c.{{$f.Name}})
}
`,
	"format/method": `{{$f := index .Fields 0}}
func (c {{.Type}}) String() string {
	return fmt.Sprintf("{{$f.Name}}=%v", c.{{$f.Name}})
}
`,
	"encode/func": `
func {{.Type}}Encode(c {{.Type}}) map[string]string {
	return map[string]string{ {{- range .Fields}}
		"{{.Name}}": fmt.Sprint(c.{{.Name}}),{{end}}
	}
}
`,
	"encode/method": `
func (c {{.Type}}) Encode() map[string]string {
	return map[string]string{ {{- range .Fields}}
		"{{.Name}}": fmt.Sprint(c.{{.Name}}),{{end}}
	}
}
`,
	"decode/func": `
func Decode{{.Type}}(m map[string]string) {{.Type}} {
	var c {{.Type}}{{range .Fields}}
	fmt.Sscan(m["{{.Name}}"], &c.{{.Name}}){{end}}
	return c
}
`,
	"decode/method": `
func (c *{{.Type}}) Decode(m map[string]string) { {{- range .Fields}}
	fmt.Sscan(m["{{.Name}}"], &c.{{.Name}}){{end}}
}
`,
	"dispatch/func": `
func {{.Type}}Get(c {{.Type}}, name string) {{.Elem}} {
	switch name {
{{- range .Fields}}
	case "{{.Name}}":
		return c.{{.Name}}
{{- end}}
	}
	var zero {{.Elem}}
	return zero
}
`,
	"dispatch/method": `
type Mock{{.Type}} struct { {{- range .Fields}}
	{{.Name}}Ret {{.Type}}{{end}}
}
{{range .Fields}}
func (m *Mock{{$.Type}}) {{.Name}}() {{.Type}} {
	return m.{{.Name}}Ret
}
{{end}}`,
	"table/func": `
const _{{.Type}}_name = "{{.Names}}"

var _{{.Type}}_index = [...]uint8{0{{range .Index}}, {{.}}{{end}}}

func {{.Type}}Name(i {{.Type}}) string {
	return _{{.Type}}_name[_{{.Type}}_index[i]:_{{.Type}}_index[i+1]]
}
`,
	"table/method": `
const _{{.Type}}_name = "{{.Names}}"

var _{{.Type}}_index = [...]uint8{0{{range .Index}}, {{.}}{{end}}}

func (i {{.Type}}) String() string {
	return _{{.Type}}_name[_{{.Type}}_index[i]:_{{.Type}}_index[i+1]]
}
`,
	"copy/method": `{{range .Fields}}
func (c {{$.Type}}) With{{.Up}}({{.Name}} {{.Type}}) {{$.Type}} {
	c.{{.Name}} = {{.Name}}
	return c
}
{{end}}`,
}

func main() {
	shape, as, typ, err := parseFlags(os.Args[1:])
	if err == nil {
		err = run(shape, as, typ)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

// parseFlags reads -shape=, -as= and -type= (the line is short enough not to need package flag). An unknown flag, a repeated one or a missing
// one is an error, so that a typo in a go:generate line fails at once and says what it is. -as is not needed by the shapes that have no
// func/method form, so it may be missing only when the shape has no such template; run tells that.
func parseFlags(args []string) (shape, as string, types []string, err error) {
	got := map[string]string{}
	for _, a := range args {
		name, v, ok := strings.Cut(strings.TrimPrefix(a, "-"), "=")
		if !strings.HasPrefix(a, "-") || !ok {
			return "", "", nil, fmt.Errorf("%q is not a flag of the form -name=value", a)
		}
		switch name {
		case "shape", "as", "type":
		default:
			return "", "", nil, fmt.Errorf("unknown flag -%s (the flags are -shape, -as and -type)", name)
		}
		if _, dup := got[name]; dup {
			return "", "", nil, fmt.Errorf("flag -%s is given twice", name)
		}
		got[name] = v
	}
	for _, name := range []string{"shape", "as", "type"} {
		if got[name] == "" {
			return "", "", nil, fmt.Errorf("missing flag -%s", name)
		}
	}
	return got["shape"], got["as"], strings.Split(got["type"], ","), nil
}

func run(shape, as string, typeNames []string) error {
	tmpl, ok := templates[shape+"/"+as]
	if !ok {
		return fmt.Errorf("-shape=%s -as=%s: no such generator", shape, as)
	}
	in := os.Getenv("GOFILE")
	if in == "" {
		in = "fixture.go"
	}
	src, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	structs, consts, notIota, err := declsOf(in, src)
	if err != nil {
		return err
	}
	out := strings.TrimSuffix(in, ".go") + "_gen.go"
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by \"gen -shape=%s -as=%s -type=%s\"; DO NOT EDIT.\n\npackage main\n\nimport rt \"github.com/yagihash/rivus-bench/harness/rt/go\"\n", shape, as, strings.Join(typeNames, ","))
	switch shape {
	case "format", "encode", "decode":
		b.WriteString("\nimport \"fmt\"\n")
	}
	t := template.Must(template.New(shape).Parse(tmpl))
	for _, n := range typeNames {
		fs, cs := structs[n], consts[n]
		if len(fs) == 0 && len(cs) == 0 {
			return fmt.Errorf("%s: no struct or interface type %s with fields or methods, and no constants of type %s", in, n, n)
		}
		if shape == "table" {
			if why := notIota[n]; why != "" {
				return fmt.Errorf("%s: -shape=table needs the constants of %s to be iota from 0 with no gap, as stringer reads them: %s", in, n, why)
			}
			if total := len(strings.Join(cs, "")); total > 255 {
				return fmt.Errorf("%s: -shape=table keeps the offsets of the names of %s in a [...]uint8, and its names are %d bytes long (at most 255)", in, n, total)
			}
		}
		d := data{Type: n, Fields: fs, Names: strings.Join(cs, "")}
		if len(fs) > 0 {
			d.Elem = fs[0].Type
		}
		for end := 0; len(cs) > 0 && len(d.Index) < len(cs); {
			end += len(cs[len(d.Index)])
			d.Index = append(d.Index, end)
		}
		if err := t.Execute(&b, d); err != nil {
			return err
		}
	}
	probed, errs := gen.InsertProbesIn(out, []byte(b.String()), src)
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return os.WriteFile(out, probed, 0o644)
}

// declsOf is what the file declares: the fields of each struct type (the methods of an interface type, which take nothing and return one
// value, with their result as the type, and the blank `_` fields of a struct left out), and the constants of each declared type, in order
// (an untyped constant belongs to no type and is left out). notIota says, for a type whose constants are not `iota` from 0 with no gap
// (an explicit value, a `_` name), why: the table shape reads them as stringer does and would give wrong names for such a type.
func declsOf(name string, src []byte) (fields map[string][]field, consts map[string][]string, notIota map[string]string, err error) {
	f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		return nil, nil, nil, err
	}
	fields, consts, notIota = map[string][]field{}, map[string][]string{}, map[string]string{}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		cur := "" // the type of the constants of the block, which the specs without one repeat
		for _, s := range g.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				var list []*ast.Field
				switch t := s.Type.(type) {
				case *ast.StructType:
					list = t.Fields.List
				case *ast.InterfaceType:
					list = t.Methods.List
				}
				for _, fl := range list {
					typ := types.ExprString(fl.Type)
					if ft, ok := fl.Type.(*ast.FuncType); ok && ft.Results != nil && len(ft.Results.List) == 1 {
						typ = types.ExprString(ft.Results.List[0].Type)
					}
					for _, n := range fl.Names {
						if n.Name == "_" {
							continue
						}
						fields[s.Name.Name] = append(fields[s.Name.Name], field{n.Name, upperFirst(n.Name), typ})
					}
				}
			case *ast.ValueSpec:
				if g.Tok != token.CONST {
					continue
				}
				switch {
				case s.Type != nil:
					cur = types.ExprString(s.Type)
				case len(s.Values) > 0:
					cur = "" // an untyped constant (or one typed by its value, which is not read)
				}
				if cur == "" {
					continue
				}
				first := len(consts[cur]) == 0
				if len(s.Values) > 0 && !(first && len(s.Values) == 1 && types.ExprString(s.Values[0]) == "iota") {
					notIota[cur] = "the value of " + s.Names[0].Name + " is written out"
				}
				for _, n := range s.Names {
					if n.Name == "_" {
						notIota[cur] = "a constant is named _"
					}
					consts[cur] = append(consts[cur], n.Name)
				}
			}
		}
	}
	return fields, consts, notIota, nil
}

// upperFirst is name with its first rune in upper case (the name of a getter).
func upperFirst(name string) string {
	r, n := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(r)) + name[n:]
}
