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
//
// It also adds the markers of the runtime: `; defer rt.S(<line>)` after each defer
// statement (rt.S) and `rt.G(<line>); ` in front of each go statement (rt.G); the
// line is the statement's line in the committed fixture. `rt.B(); ` goes in front of each
// `select {}` (rt.B). Code after a go statement on
// its line moves, and Map.Back maps it back.
func Go(src []byte) ([]byte, *Map, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		return nil, nil, err
	}
	var edits []Edit
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.DeferStmt:
			from, to := fset.Position(x.Pos()), fset.Position(x.End())
			edits = append(edits, Edit{to.Line, to.Column - 1, 0, fmt.Sprintf("; defer rt.S(%d)", from.Line)})
		case *ast.SelectStmt:
			if len(x.Body.List) == 0 { // select {}: blocks for ever; rt.B ends the goroutine's activations
				from := fset.Position(x.Pos())
				edits = append(edits, Edit{from.Line, from.Column - 1, 0, "rt.B(); "})
			}
		case *ast.GoStmt:
			from := fset.Position(x.Pos())
			edits = append(edits, Edit{from.Line, from.Column - 1, 0, fmt.Sprintf("rt.G(%d); ", from.Line)})
		}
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
