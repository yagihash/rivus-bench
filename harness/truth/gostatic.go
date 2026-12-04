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
	id, ok := sel.X.(*ast.Ident)
	if !ok || !importNames(f)[id.Name] {
		return "", fmt.Errorf("the std function is not written as pkg.Func with pkg an import (a method of a value has no static name here: call a function of a package)")
	}
	return id.Name + "." + sel.Sel.Name, nil
}
