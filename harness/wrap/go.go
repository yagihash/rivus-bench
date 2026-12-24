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
// line is the statement's line in the committed fixture. Each call of a line that holds several gets a
// line of its own (CallLines). `rt.B(); ` goes in front of each
// `select {}` (rt.B). Code after a go statement on
// its line moves, and Map.Back maps it back.
func Go(src []byte) ([]byte, *Map, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		return nil, nil, err
	}
	var edits []Edit
	for c, line := range CallLines(fset, f) {
		p := fset.Position(c.Lparen)
		edits = append(edits, Edit{p.Line, p.Column - 1, 1, fmt.Sprintf("/*line :%d:%d*/(/*line :%d:%d*/", line, p.Column, p.Line, p.Column+1)})
	}
	pullStops := stopFuncs(f)
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.DeferStmt:
			if id, ok := x.Call.Fun.(*ast.Ident); ok && pullStops[id.Name] {
				break // a std function value (iter.Pull's stop) calls no fixture function: no marker
			}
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

// stopFuncs returns the names bound to the stop function of iter.Pull or iter.Pull2 in the file
// (`next, stop := iter.Pull(..)`). A deferred call of such a name runs a std function value,
// never a fixture function, so rt.S must not follow it (rt would report an unused defer). The
// match is by name across the file, as the fixtures bind it once per function.
func stopFuncs(f *ast.File) map[string]bool {
	names := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 2 || len(as.Rhs) != 1 {
			return true
		}
		c, ok := as.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}
		s, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || (s.Sel.Name != "Pull" && s.Sel.Name != "Pull2") {
			return true
		}
		if p, ok := s.X.(*ast.Ident); !ok || p.Name != "iter" {
			return true
		}
		if id, ok := as.Lhs[1].(*ast.Ident); ok {
			names[id.Name] = true
		}
		return true
	})
	return names
}
