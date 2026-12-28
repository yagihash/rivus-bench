package truth

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
)

// via_entry of a Go std edge is decided from the source (§2.3), as Dart's is: the std
// function the fixture calls, written as the source writes it (`fmt.Println`), never a name
// read from the stack (a frame says `fmt.Fprintln`, a runtime or internal name, or whatever
// the std implementation calls, and a toolchain bump would change the truth). The site of
// the edge is the call that reaches std (`fmt.Sprint(t)`) or the range statement whose
// iterator is a call of std (`for v := range slices.Values(s)`); the entry is the function
// of that call, which has to be named `pkg.Func` with `pkg` an import of the file. Three forms of
// a call of a value have a name too, each only where the source itself shows what the value is:
// a local that holds the result of sync.OnceFunc (`sync.OnceFunc`), a reflect.Value
// (`reflect.Value.Call`), and a method of a local whose declaration writes a type of an imported
// package (`var m sync.Map`; `m.Range(f)` is `sync.Map.Range`).

var versionSuffixRe = regexp.MustCompile(`^v\d+$`)

// importNames are the names the file's imports are known by (`fmt`, `rand` for "math/rand/v2", or the alias).
func importNames(f *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, s := range f.Imports {
		p, err := strconv.Unquote(s.Path.Value)
		if err != nil {
			continue
		}
		n := path.Base(p)
		if versionSuffixRe.MatchString(n) {
			n = path.Base(path.Dir(p))
		}
		if s.Name != nil {
			n = s.Name.Name
		}
		names[n] = true
	}
	return names
}

// goViaEntry is "pkg.Func" for the std call that the node (a call, or a range statement over a call) makes.
func goViaEntry(f *ast.File, n ast.Node) (string, error) {
	var call ast.Expr
	switch n := n.(type) {
	case *ast.CallExpr:
		call = n
	case *ast.RangeStmt:
		call = n.X
	default:
		return "", fmt.Errorf("a std call from a construct that is neither a call nor a range statement")
	}
	for {
		p, ok := call.(*ast.ParenExpr)
		if !ok {
			break
		}
		call = p.X
	}
	c, ok := call.(*ast.CallExpr)
	if !ok {
		return "", fmt.Errorf("the std function is not called here (write the range expression as a call such as slices.Values(s))")
	}
	if isOnceFunc(f, c.Fun) {
		return "sync.OnceFunc", nil
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", fmt.Errorf("the std function is not written as pkg.Func")
	}
	if (sel.Sel.Name == "Call" || sel.Sel.Name == "CallSlice") && isReflectValue(f, sel.X) {
		return "reflect.Value." + sel.Sel.Name, nil
	}
	id, ok := sel.X.(*ast.Ident)
	if ok {
		if typ, ok := writtenType(f, id); ok {
			return typ + "." + sel.Sel.Name, nil
		}
	}
	if !ok || id.Obj != nil || !importNames(f)[id.Name] { // an Obj is a declaration of the file, not an import
		return "", fmt.Errorf("the std function is not written as pkg.Func with pkg an import (a method of a value has a name only for a local declared with its type, `var m sync.Map`, and never assigned again or addressed)")
	}
	return id.Name + "." + sel.Sel.Name, nil
}

// isOnceFunc reports whether e is a local declared as `f := sync.OnceFunc(..)` and never assigned again: a call of it
// is the call that reaches std, which runs the function sync.OnceFunc was given.
func isOnceFunc(f *ast.File, e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	if !ok || id.Obj == nil || !importNames(f)["sync"] {
		return false
	}
	decl, ok := id.Obj.Decl.(*ast.AssignStmt)
	if !ok || len(decl.Lhs) != 1 || len(decl.Rhs) != 1 {
		return false
	}
	c, ok := decl.Rhs[0].(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "OnceFunc" {
		return false
	}
	if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "sync" || pkg.Obj != nil {
		return false
	}
	return keepsValue(f, id.Obj, decl)
}

// keepsValue reports whether the local obj keeps the value that its declaration decl gives it, as far as the source shows:
// no other assignment statement or range statement assigns it, and its address is not taken with `&`.
func keepsValue(f *ast.File, obj *ast.Object, decl any) bool {
	is := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)
		return ok && id.Obj == obj
	}
	kept := true
	ast.Inspect(f, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.AssignStmt:
			if s != decl && slices.ContainsFunc(s.Lhs, is) {
				kept = false
			}
		case *ast.RangeStmt:
			if s.Tok == token.ASSIGN && (is(s.Key) || is(s.Value)) {
				kept = false
			}
		case *ast.UnaryExpr:
			if s.Op == token.AND && is(s.X) {
				kept = false
			}
		}
		return true
	})
	return kept
}

// writtenType is "pkg.Type" when e is a local whose declaration writes that type of an imported package (`var x pkg.Type`,
// `x := pkg.Type{..}`, `x := &pkg.Type{..}`, `x := new(pkg.Type)`) and that keeps the value (keepsValue). A parameter, a
// field, a package variable and a local set from any other expression have none: nothing here is inferred.
func writtenType(f *ast.File, e *ast.Ident) (string, bool) {
	if e.Obj == nil || !inFunc(f, e.Obj.Pos()) {
		return "", false
	}
	var typ ast.Expr
	switch d := e.Obj.Decl.(type) {
	case *ast.ValueSpec:
		if len(d.Values) == 0 {
			typ = d.Type
		}
	case *ast.AssignStmt:
		if d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
			return "", false
		}
		switch x := d.Rhs[0].(type) {
		case *ast.CompositeLit:
			typ = x.Type
		case *ast.UnaryExpr:
			if c, ok := x.X.(*ast.CompositeLit); ok && x.Op == token.AND {
				typ = c.Type
			}
		case *ast.CallExpr:
			if fn, ok := x.Fun.(*ast.Ident); ok && fn.Name == "new" && fn.Obj == nil && len(x.Args) == 1 {
				typ = x.Args[0]
			}
		}
	}
	sel, ok := typ.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Obj != nil || !importNames(f)[pkg.Name] || !keepsValue(f, e.Obj, e.Obj.Decl) {
		return "", false
	}
	return pkg.Name + "." + sel.Sel.Name, true
}

// inFunc reports whether pos is inside a function declaration or a function literal of the file.
func inFunc(f *ast.File, pos token.Pos) bool {
	in := false
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			in = in || (n.Pos() <= pos && pos < n.End())
		}
		return !in
	})
	return in
}

// isReflectValue reports whether e is a reflect.Value as the source makes it: a call of
// reflect.ValueOf, or of `.MethodByName`, `.Method` or `.Elem` on a reflect.Value, or a local that every assignment
// in its function sets from such a call. A method call on such a value has a name here (D2:
// reflect's Call and CallSlice run the fixture function they are given, so the call reaches std and
// std calls back), as has one on a local whose declaration writes its std type (writtenType); a
// method of any other value fails the take.
func isReflectValue(f *ast.File, e ast.Expr) bool {
	scope := ast.Node(f) // the function around e: a local of another function with the same name is not the one;
	// the whole FuncDecl is the scope, so a local of a closure in it counts too: that fails toward stricter
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Pos() <= e.Pos() && e.End() <= fd.End() {
			scope = fd
		}
	}
	return (&reflectScan{f: f, scope: scope, active: map[string]bool{}, done: map[string]bool{}}).value(e)
}

// reflectScan is one isReflectValue: the file, the function to look for assignments in, the locals being resolved (an assignment
// cycle `f = f`, `a := b; b := a` is not a reflect value) and the ones resolved (a name is resolved once).
type reflectScan struct {
	f            *ast.File
	scope        ast.Node
	active, done map[string]bool
}

func (r *reflectScan) value(e ast.Expr) bool {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	switch x := e.(type) {
	case *ast.CallExpr:
		sel, ok := x.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "reflect" && sel.Sel.Name == "ValueOf" {
			return importNames(r.f)["reflect"]
		}
		switch sel.Sel.Name {
		case "MethodByName", "Method", "Elem": // of a reflect.Value; the same names on any other value (`t.Method(0)`) are not
			return r.value(sel.X)
		}
		return false
	case *ast.Ident:
		if v, ok := r.done[x.Name]; ok {
			return v
		}
		if r.active[x.Name] {
			return false
		}
		r.active[x.Name] = true
		defer delete(r.active, x.Name)
		set := 0
		ok := true
		ast.Inspect(r.scope, func(n ast.Node) bool {
			switch s := n.(type) {
			case *ast.AssignStmt:
				for i, l := range s.Lhs {
					if id, isID := l.(*ast.Ident); isID && id.Name == x.Name {
						set++
						if len(s.Rhs) != len(s.Lhs) || !r.value(s.Rhs[i]) {
							ok = false
						}
					}
				}
			case *ast.ValueSpec:
				for i, id := range s.Names {
					if id.Name == x.Name {
						set++
						if len(s.Values) != len(s.Names) || !r.value(s.Values[i]) {
							ok = false
						}
					}
				}
			}
			return true
		})
		r.done[x.Name] = set > 0 && ok
		return r.done[x.Name]
	}
	return false
}
