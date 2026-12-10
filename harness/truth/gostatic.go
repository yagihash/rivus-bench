package truth

import (
	"fmt"
	"go/ast"
	"path"
	"regexp"
	"strconv"
)

// via_entry of a Go std edge is decided from the source (§2.3), as Dart's is: the std
// function the fixture calls, written as the source writes it (`fmt.Println`), never a name
// read from the stack (a frame says `fmt.Fprintln`, a runtime or internal name, or whatever
// the std implementation calls, and a toolchain bump would change the truth). The site of
// the edge is the call that reaches std (`fmt.Sprint(t)`) or the range statement whose
// iterator is a call of std (`for v := range slices.Values(s)`); the entry is the function
// of that call, which has to be named `pkg.Func` with `pkg` an import of the file.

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
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", fmt.Errorf("the std function is not written as pkg.Func")
	}
	if (sel.Sel.Name == "Call" || sel.Sel.Name == "CallSlice") && isReflectValue(f, sel.X) {
		return "reflect.Value." + sel.Sel.Name, nil
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || !importNames(f)[id.Name] {
		return "", fmt.Errorf("the std function is not written as pkg.Func with pkg an import (a method of a value has no static name here: call a function of a package)")
	}
	return id.Name + "." + sel.Sel.Name, nil
}

// isReflectValue reports whether e is a reflect.Value as the source makes it: a call of
// reflect.ValueOf, of a `.MethodByName` or of a `.Method`, or a local that every assignment
// in the file sets from such a call. This is the one form of a method call on a std value
// that has a name here (D2: reflect's Call and CallSlice run the fixture function they are
// given, so the call reaches std and std calls back); any other value still fails the take.
func isReflectValue(f *ast.File, e ast.Expr) bool { return isReflectValueSeen(f, e, map[string]bool{}) }

// isReflectValueSeen is isReflectValue with the locals already being resolved: an assignment cycle (`f = f`, `a := b; b := a`) is not a reflect value.
func isReflectValueSeen(f *ast.File, e ast.Expr, seen map[string]bool) bool {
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
			return importNames(f)["reflect"]
		}
		return sel.Sel.Name == "MethodByName" || sel.Sel.Name == "Method"
	case *ast.Ident:
		if seen[x.Name] {
			return false
		}
		seen[x.Name] = true
		defer delete(seen, x.Name)
		set := 0
		ok := true
		ast.Inspect(f, func(n ast.Node) bool {
			switch s := n.(type) {
			case *ast.AssignStmt:
				for i, l := range s.Lhs {
					if id, isID := l.(*ast.Ident); isID && id.Name == x.Name {
						set++
						if len(s.Rhs) != len(s.Lhs) || !isReflectValueSeen(f, s.Rhs[i], seen) {
							ok = false
						}
					}
				}
			case *ast.ValueSpec:
				for i, id := range s.Names {
					if id.Name == x.Name {
						set++
						if len(s.Values) != len(s.Names) || !isReflectValueSeen(f, s.Values[i], seen) {
							ok = false
						}
					}
				}
			}
			return true
		})
		return set > 0 && ok
	}
	return false
}
