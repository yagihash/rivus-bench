package truth

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// The via_entry of a Go std edge is the call as the source writes it, whatever the frames say.
func TestGoViaEntry(t *testing.T) {
	const head = "package main\n\nimport (\n\t\"fmt\"\n\t\"io\"\n\tr \"math/rand/v2\"\n\t\"slices\"\n)\n\nfunc f(w io.Writer, s []int) {\n"
	cases := []struct{ body, want, err string }{
		{"fmt.Println(1)", "fmt.Println", ""},
		{"fmt.Fprintln(w, 1)", "fmt.Fprintln", ""},
		{"for range slices.Values(s) {\n}", "slices.Values", ""},
		{"for range (slices.Values(s)) {\n}", "slices.Values", ""},
		{"x := r.IntN(2)", "r.IntN", ""},
		{"w.Write(1)", "", "pkg.Func"},
		{"for range s {\n}", "", "not called"},
		{"for range iter(s) {\n}", "", "pkg.Func"},
	}
	for _, c := range cases {
		src := head + "\t" + c.body + "\n}\n"
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "fixture.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		var site ast.Node
		switch st := f.Decls[len(f.Decls)-1].(*ast.FuncDecl).Body.List[0].(type) {
		case *ast.ExprStmt:
			site = st.X
		case *ast.AssignStmt:
			site = st.Rhs[0]
		default:
			site = st
		}
		got, err := goViaEntry(f, site)
		switch {
		case c.err == "" && (err != nil || got != c.want):
			t.Errorf("%q: got %q, %v, want %q", c.body, got, err, c.want)
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%q: got %q, %v, want an error with %q", c.body, got, err, c.err)
		}
	}
}
