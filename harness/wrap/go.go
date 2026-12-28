package wrap

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
)

// Go wraps a Go fixture: the entry probe `rt.P("<id>")` that is the first statement of a
// function body becomes `defer rt.P("<id>")()`, whose exit hook records how the call
// ends (§2.4). A range-over-func body keeps its `rt.PB("<id>")`: a defer in a loop body
// belongs to the enclosing function. The text goes on the probe's own line, after the
// body's opening brace, so no column of other code moves.
//
// It also adds the markers of the runtime: `; defer rt.S(<line>)` after each defer
// statement (rt.S) and `rt.G(<line>); ` in front of each go statement (rt.G). A deferred
// call that no fixture function takes the marker of gets no rt.S: iter.Pull's stop (stopFuncs),
// the Close of a file of os (osFiles) and the driver's sink or sinkString, deferred itself
// (driverSinks). The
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
	pullStops, files, sinks := stopFuncs(f), osFiles(f), driverSinks(f)
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.DeferStmt:
			if id, ok := x.Call.Fun.(*ast.Ident); ok && pullStops[id.Name] {
				break // a std function value (iter.Pull's stop) calls no fixture function: no marker
			}
			if id, ok := x.Call.Fun.(*ast.Ident); ok && sinks[id.Name] {
				break // the sink is in the driver's main.go, so no fixture function takes a marker
			}
			if s, ok := x.Call.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Close" {
				if id, ok := s.X.(*ast.Ident); ok && files[id.Name] {
					break // (*os.File).Close calls no fixture function: no marker
				}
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

// osFiles returns the names that the file binds to the first result of os.Open, os.Create or
// os.OpenFile and to nothing else, so that a deferred Close of one is (*os.File).Close. As in
// stopFuncs the match is by name across the file: a name that is also bound otherwise
// anywhere in it (an assignment, a parameter or result, a range variable, a var that is not a
// bare *os.File, a type or a function) is left out, so that its defer keeps the marker and no
// call of a fixture function is hidden. There are none when the file does not import "os"
// under that name or also binds the name os.
func osFiles(f *ast.File) map[string]bool {
	imported := false
	files, others := map[string]bool{}, map[string]bool{}
	for _, imp := range f.Imports {
		if imp.Path.Value == `"os"` && (imp.Name == nil || imp.Name.Name == "os") {
			imported = true
		}
	}
	// lhs = rhs: the first name of an os constructor is a file, any other name is not.
	bindings(f, func(lhs, rhs []ast.Expr, typ ast.Expr) {
		if len(rhs) == 0 && typ != nil && isOSFile(typ) {
			return
		}
		if len(lhs) > 0 && len(rhs) == 1 && opensFile(rhs[0]) {
			if id, ok := lhs[0].(*ast.Ident); ok {
				files[id.Name] = true
				lhs = lhs[1:]
			}
		}
		for _, e := range lhs {
			if id, ok := e.(*ast.Ident); ok {
				others[id.Name] = true
			}
		}
	})
	if !imported || files["os"] || others["os"] {
		return nil
	}
	for name := range others {
		delete(files, name)
	}
	return files
}

// driverSinks returns those of the names sink and sinkString that the file binds nowhere, so
// that a call of one is the sink of the driver's main.go. As in stopFuncs the match is by name
// across the file. A dot import can bind either, so there are none with one.
func driverSinks(f *ast.File) map[string]bool {
	names := map[string]bool{"sink": true, "sinkString": true}
	bindings(f, func(lhs, _ []ast.Expr, _ ast.Expr) {
		for _, e := range lhs {
			if id, ok := e.(*ast.Ident); ok {
				if id.Name == "." {
					clear(names)
				}
				delete(names, id.Name)
			}
		}
	})
	return names
}

// bindings calls bind for each place in the file that binds names: an assignment, a var or
// const (typ is its written type, if any), a range clause, a function (not a method), a type,
// a receiver, parameter, result or type parameter, and an import under a name that is not its
// path.
func bindings(f *ast.File, bind func(lhs, rhs []ast.Expr, typ ast.Expr)) {
	names := func(ids ...*ast.Ident) []ast.Expr {
		out := make([]ast.Expr, len(ids))
		for i, id := range ids {
			out[i] = id
		}
		return out
	}
	fields := func(lists ...*ast.FieldList) {
		for _, l := range lists {
			if l == nil {
				continue
			}
			for _, field := range l.List {
				bind(names(field.Names...), nil, nil)
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ImportSpec:
			if x.Name != nil && x.Path.Value != strconv.Quote(x.Name.Name) {
				bind(names(x.Name), nil, nil)
			}
		case *ast.AssignStmt:
			bind(x.Lhs, x.Rhs, nil)
		case *ast.ValueSpec:
			bind(names(x.Names...), x.Values, x.Type)
		case *ast.RangeStmt:
			bind([]ast.Expr{x.Key, x.Value}, nil, nil)
		case *ast.FuncDecl:
			fields(x.Recv)
			if x.Recv == nil {
				bind(names(x.Name), nil, nil)
			}
		case *ast.FuncType:
			fields(x.TypeParams, x.Params, x.Results)
		case *ast.TypeSpec:
			fields(x.TypeParams)
			bind(names(x.Name), nil, nil)
		}
		return true
	})
}

// opensFile reports whether e is a call of os.Open, os.Create or os.OpenFile.
func opensFile(e ast.Expr) bool {
	c, ok := e.(*ast.CallExpr)
	return ok && (isOSName(c.Fun, "Open") || isOSName(c.Fun, "Create") || isOSName(c.Fun, "OpenFile"))
}

// isOSFile reports whether e is the type *os.File.
func isOSFile(e ast.Expr) bool {
	s, ok := e.(*ast.StarExpr)
	return ok && isOSName(s.X, "File")
}

// isOSName reports whether e is written os.<name>.
func isOSName(e ast.Expr, name string) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != name {
		return false
	}
	p, ok := s.X.(*ast.Ident)
	return ok && p.Name == "os"
}
