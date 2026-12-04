package wrap

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

// Go wraps a Go fixture: the entry probe `rt.P("<id>")` that is the first statement of a
// function body becomes `defer rt.P("<id>")()`, whose exit hook records how the call
// ends (§2.4). A range-over-func body keeps its `rt.PB("<id>")`: a defer in a loop body
// belongs to the enclosing function. The text goes on the probe's own line, after the
// body's opening brace, so no column of other code moves.
func Go(src []byte) ([]byte, *Map, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		return nil, nil, err
	}
	var edits []Edit
	ast.Inspect(f, func(n ast.Node) bool {
		b, ok := n.(*ast.BlockStmt)
		if !ok || len(b.List) == 0 {
			return true
		}
		st, ok := b.List[0].(*ast.ExprStmt)
		if !ok {
			return true
		}
		c, ok := st.X.(*ast.CallExpr)
		if !ok {
			return true
		}
		if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "P" {
			if x, ok := s.X.(*ast.Ident); ok && x.Name == "rt" {
				from, to := fset.Position(c.Pos()), fset.Position(c.End())
				if from.Line != to.Line {
					err = fmt.Errorf("fixture.go:%d: the probe spans lines", from.Line)
				}
				edits = append(edits, Edit{from.Line, from.Column - 1, 0, "defer "}, Edit{to.Line, to.Column - 1, 0, "()"})
			}
		}
		return true
	})
	if err != nil {
		return nil, nil, err
	}
	return Apply(src, edits)
}
