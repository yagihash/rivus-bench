package truth

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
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

// reflect's Call and CallSlice are the one std method call with a name: the value has to come from reflect.ValueOf, MethodByName or Method.
func TestGoViaEntryReflect(t *testing.T) {
	cases := []struct {
		file string
		want []string // the via_entry (or "!" for a failure) of each Call or CallSlice, in source order
	}{
		{"testdata/reflect/call.go", []string{"reflect.Value.Call", "reflect.Value.Call", "reflect.Value.CallSlice", "reflect.Value.Call"}},
		{"testdata/reflect/other.go", []string{"!", "!", "!", "!", "reflect.Value.Call", "!", "!"}},
	}
	for _, c := range cases {
		src, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), c.file, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Call" || sel.Sel.Name == "CallSlice") {
					v, err := goViaEntry(f, call)
					if err != nil {
						v = "!"
					}
					got = append(got, v)
				}
			}
			return true
		})
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.file, got, c.want)
		}
	}
}

// A reflect call that a run observes (via std) is an implicit std-callback at the Call, with the entry reflect.Value.Call; without the kind it still fails.
func TestResolveReflectCall(t *testing.T) {
	src, err := os.ReadFile("testdata/reflect/call.go")
	if err != nil {
		t.Fatal(err)
	}
	edge := Edge{Line: 14, Callee: "x add", Via: "std"}
	got, err := Resolve(src, []string{"std-callback"}, []Edge{edge})
	if err != nil {
		t.Fatal(err)
	}
	if r := got[0]; r.Col != 2 || !r.Implicit || r.Kind != "std-callback" || r.ViaEntry != "reflect.Value.Call" {
		t.Errorf("got %+v", r)
	}
	if _, err := Resolve(src, nil, []Edge{edge}); err == nil {
		t.Error("want an error: std-callback is not listed")
	}
}

// A call of a local that is only ever the result of sync.OnceFunc reaches std, with the entry sync.OnceFunc; any other call of a local fails.
func TestGoViaEntryOnceFunc(t *testing.T) {
	cases := []struct{ body, want string }{
		{"g := sync.OnceFunc(h)\n\tg()", "sync.OnceFunc"},
		{"g := sync.OnceFunc(h)\n\tg = h\n\tg()", "!"},
		{"g := h\n\tg()", "!"},
		{"g := sync.OnceFunc(h)\n\tfunc(g func()) {\n\t\tg()\n\t}(g)", "!"},
	}
	for _, c := range cases {
		src := "package main\n\nimport \"sync\"\n\nfunc f(h func()) {\n\t" + c.body + "\n}\n"
		f, err := parser.ParseFile(token.NewFileSet(), "fixture.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		var call *ast.CallExpr
		ast.Inspect(f, func(n ast.Node) bool {
			if x, ok := n.(*ast.CallExpr); ok {
				if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "g" {
					call = x
				}
			}
			return true
		})
		got, err := goViaEntry(f, call)
		if err != nil {
			got = "!"
		}
		if got != c.want {
			t.Errorf("%q: got %q, %v, want %q", c.body, got, err, c.want)
		}
	}
}

// A method of a local whose declaration writes a type of an imported package has the entry pkg.Type.Method; any other value has none.
func TestGoViaEntryTypedLocal(t *testing.T) {
	cases := []struct{ body, want string }{
		{"var m sync.Map\n\tm.Range(nil)", "sync.Map.Range"},
		{"m := sync.Map{}\n\tm.Range(nil)", "sync.Map.Range"},
		{"m := &sync.Map{}\n\tm.Range(nil)", "sync.Map.Range"},
		{"m := new(sync.Map)\n\tm.Range(nil)", "sync.Map.Range"},
		{"m := &http.Client{Transport: t}\n\tm.Get(\"\")", "http.Client.Get"},
		{"var m sync.Map\n\tfunc() {\n\t\tm.Range(nil)\n\t}()", "sync.Map.Range"},
		{"var m sync.Map\n\tm.Range(nil)\n\tm = sync.Map{}", "!"},
		{"m := new(sync.Map)\n\tfor _, m = range ms {\n\t}\n\tm.Range(nil)", "!"},
		{"var m sync.Map\n\tuse(&m)\n\tm.Range(nil)", "!"},
		{"var m sync.Map\n\tuse(&(m))\n\tm.Range(nil)", "!"},
		{"m := newMap()\n\tm.Range(nil)", "!"},
		{"var m = newMap()\n\tm.Range(nil)", "!"},
		{"var m *sync.Map\n\tm.Range(nil)", "!"},
		{"var m local\n\tm.Range(nil)", "!"},
		{"m := s.m\n\tm.Range(nil)", "!"},
		{"s.m.Range(nil)", "!"},
		{"p.Range(nil)", "!"},
		{"pkgVar.Range(nil)", "!"},
		{"sync := newMap()\n\tsync.Range(nil)", "!"},
		{"g := sync.OnceFunc(h)\n\tfor _, g = range fs {\n\t}\n\tg()", "!"},
		{"g := sync.OnceFunc(h)\n\tuse(&g)\n\tg()", "!"},
	}
	for _, c := range cases {
		src := "package main\n\nimport (\n\t\"net/http\"\n\t\"sync\"\n)\n\nvar pkgVar sync.Map\n\nfunc f(p *sync.Map) {\n\t" + c.body + "\n}\n"
		f, err := parser.ParseFile(token.NewFileSet(), "fixture.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		var call *ast.CallExpr
		ast.Inspect(f, func(n ast.Node) bool {
			if x, ok := n.(*ast.CallExpr); ok {
				switch fn := x.Fun.(type) {
				case *ast.Ident:
					if fn.Name == "g" {
						call = x
					}
				case *ast.SelectorExpr:
					if fn.Sel.Name == "Range" || fn.Sel.Name == "Get" {
						call = x
					}
				}
			}
			return true
		})
		got, err := goViaEntry(f, call)
		if err != nil {
			got = "!"
		}
		if got != c.want {
			t.Errorf("%q: got %q, %v, want %q", c.body, got, err, c.want)
		}
	}
}
