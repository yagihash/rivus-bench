// Package gen renders the Go fixtures from templates/go/*.tmpl and the table
// (docs/DESIGN.md §2.1, §2.3, §5, §8.5). Stdlib only; output is deterministic.
package gen

import (
	"bytes"
	"embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/yagihash/rivus-bench/harness/table"
)

const (
	// K is the loop bound of the templates (§2.1) and MaxD the static limit of rt.D() per run.
	K    = 2
	MaxD = 6
	file = "fixture.go"
)

//go:embed driver.tmpl
var driverFS embed.FS

// ID is the fixture id: <kind>--<variant> lower-cased and normalized to [a-z0-9-] (§3).
func ID(r table.Row) string {
	id := norm(r.Kind)
	if r.Variant != "-" {
		id += "--" + norm(r.Variant)
	}
	return id
}

func norm(s string) string {
	b := []byte(strings.ToLower(s))
	for i, c := range b {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			b[i] = '-'
		}
	}
	return strings.Trim(string(b), "-")
}

// Render renders one template for a row. The data are Kind, Variant and K.
func Render(name, text string, r table.Row) ([]byte, error) {
	t, err := template.New(name).Option("missingkey=error").Funcs(template.FuncMap{"probe": probe}).Parse(text)
	if err != nil {
		return nil, fmt.Errorf("%s: template does not parse: %w", name, err)
	}
	var buf bytes.Buffer
	data := map[string]any{"Kind": r.Kind, "Variant": r.Variant, "K": K}
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return buf.Bytes(), nil
}

func parse(src []byte) (*token.FileSet, *ast.File, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	return fset, f, err
}

// funcName is the probe name of a declaration: F, or T.M for a method.
func funcName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return d.Name.Name
	}
	t := d.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.ParenExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.Name + "." + d.Name.Name
		default:
			return "?." + d.Name.Name
		}
	}
}

// InsertProbes writes rt.P("fixture.go:<line>:<col> <Name>"); right after the opening
// brace of every function declaration. The text goes on the brace's line, so no line
// moves; the brace has to end its line so that no column moves either. Positions come
// from the source before the insertion. It also writes "; defer rt.S(<line>)" after
// each defer statement (see rt.S). Output is not gofmt-ed.
func InsertProbes(src []byte) ([]byte, []string) {
	fset, f, err := parse(src)
	if err != nil {
		return nil, []string{err.Error()}
	}
	var errs []string
	type ins struct {
		off  int
		text string
	}
	var all []ins
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		p := fset.Position(fd.Name.Pos())
		lb := fset.Position(fd.Body.Lbrace)
		if rest := src[lb.Offset+1:]; len(rest) > 0 && rest[0] != '\n' && !bytes.HasPrefix(rest, []byte("\r\n")) {
			errs = append(errs, fmt.Sprintf("%s:%d:%d: the opening brace of %s must end its line", file, lb.Line, lb.Column, funcName(fd)))
			continue
		}
		all = append(all, ins{lb.Offset + 1, fmt.Sprintf("rt.P(%q)", fmt.Sprintf("%s:%d:%d %s", file, p.Line, p.Column, funcName(fd)))})
	}
	// rt.S marks each defer statement of a named call (a function literal is not a probed
	// callee); the text goes on the statement's line after it
	ast.Inspect(f, func(n ast.Node) bool {
		if d, ok := n.(*ast.DeferStmt); ok {
			if _, lit := d.Call.Fun.(*ast.FuncLit); !lit {
				all = append(all, ins{fset.Position(d.End()).Offset, fmt.Sprintf("; defer rt.S(%d)", fset.Position(d.Pos()).Line)})
			}
		}
		return true
	})
	sort.SliceStable(all, func(a, b int) bool { return all[a].off < all[b].off })
	var out bytes.Buffer
	last := 0
	for _, i := range all {
		out.Write(src[last:i.off])
		out.WriteString(i.text)
		last = i.off
	}
	out.Write(src[last:])
	return out.Bytes(), errs
}

func isRT(c *ast.CallExpr, names ...string) bool {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	if !ok || x.Name != "rt" {
		return false
	}
	for _, n := range names {
		if s.Sel.Name == n {
			return true
		}
	}
	return false
}

// Check returns the static problems of a rendered fixture: more than MaxD rt.D() per
// run (call sites, each multiplied by K for every loop around it) and more than one call
// expression on a source line, rt.T/rt.D/rt.P not counted (§8.5).
func Check(src []byte) []string {
	fset, f, err := parse(src)
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	perLine := map[int]int{}
	d := 0
	var walk func(n ast.Node, mult int)
	walk = func(n ast.Node, mult int) {
		ast.Inspect(n, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				if x != n {
					walk(x, mult*K) // a loop: its whole subtree counts K times more
					return false
				}
			case *ast.CallExpr:
				if isRT(x, "D") {
					d += mult
				} else if !isRT(x, "T", "P", "S") {
					perLine[fset.Position(x.Pos()).Line]++
				}
			}
			return true
		})
	}
	for _, decl := range f.Decls {
		walk(decl, 1)
	}
	if d > MaxD {
		errs = append(errs, fmt.Sprintf("%s: %d rt.D() calls per run counting loops %d times (limit %d)", file, d, K, MaxD))
	}
	var lines []int
	for l, c := range perLine {
		if c > 1 {
			lines = append(lines, l)
		}
	}
	sort.Ints(lines)
	for _, l := range lines {
		errs = append(errs, fmt.Sprintf("%s:%d: %d call expressions on one line (at most one besides rt.T/rt.D/rt.P)", file, l, perLine[l]))
	}
	return errs
}

// build checks and probes one rendered template and returns the files of its fixture directory.
func build(lang string, src []byte) (map[string][]byte, []string) {
	if lang == "dart" {
		return buildDart(src)
	}
	problems := Check(src)
	probed, perrs := InsertProbes(src)
	driver, _ := driverFS.ReadFile("driver.tmpl")
	return map[string][]byte{"fixture.go": probed, "main.go": driver}, append(problems, perrs...)
}

// Generate writes fixtures/<lang>/<id>/{fixture.go,main.go} (Dart: fixture.dart, main.dart)
// for every template row and removes the directories of fixtures that no longer exist. All problems are returned.
func Generate(root, lang string) []string {
	rows, err := table.Load(filepath.Join(root, "templates", lang, "table.json"))
	if err != nil {
		return []string{err.Error()}
	}
	out := filepath.Join(root, "fixtures", lang)
	var errs []string
	want := map[string]bool{}
	for _, r := range rows {
		if r.State != "template" {
			continue
		}
		id := ID(r)
		bad := func(m string) { errs = append(errs, id+": "+m) }
		if want[id] {
			bad("fixture id is not unique")
			continue
		}
		want[id] = true
		if r.Template == "" {
			bad("state is template but the row names no template")
			continue
		}
		text, err := os.ReadFile(filepath.Join(root, "templates", lang, r.Template))
		if err != nil {
			bad(err.Error())
			continue
		}
		src, err := Render(r.Template, string(text), r)
		if err != nil {
			bad(err.Error())
			continue
		}
		files, problems := build(lang, src)
		for _, p := range problems {
			bad(p)
		}
		if len(problems) > 0 {
			continue
		}
		dir := filepath.Join(out, id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			bad(err.Error())
			continue
		}
		for name, data := range files {
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				bad(err.Error())
			}
		}
	}
	if ents, err := os.ReadDir(out); err == nil {
		for _, e := range ents {
			if e.IsDir() && !want[e.Name()] {
				if err := os.RemoveAll(filepath.Join(out, e.Name())); err != nil {
					errs = append(errs, err.Error())
				}
			}
		}
	}
	sort.Strings(errs)
	return errs
}

// Count returns the static number of rt.D() call sites and rt.T marks of a fixture
// (each site once, loops not multiplied; COVERAGE.md shows them).
func Count(src []byte) (d, t int, err error) {
	_, f, err := parse(src)
	if err != nil {
		return 0, 0, err
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if isRT(c, "D") {
				d++
			} else if isRT(c, "T") {
				t++
			}
		}
		return true
	})
	return d, t, nil
}
