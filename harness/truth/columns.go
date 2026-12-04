package truth

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// Edge is one observed (site, callee) of a fixture; Line is the site's line.
type Edge struct {
	Line     int
	Col      int // the site's column when the driver reports it (Dart), else 0
	Callee   string
	Via      string
	ViaEntry string
	Setter   bool   // Dart: the callee is declared `set name(...)`, told apart from a getter of the same name
	ForIn    bool   // Dart: the site is the iterable of a for-in loop
	Ctor     string // Dart: the constructor that makes an implicit super() call, whose site the harness restores from the source
	Stmt     int    // line of the statement that caused an implicit call (Go `defer`, Dart `late` declaration), else 0
}

// Resolved is an Edge with the site's real column and its classification (§2.3).
type Resolved struct {
	Edge         // Col is the site's real column
	StmtCol  int // column of that statement
	Implicit bool
	Kind     string // the row's implicit-call kind; "" for an explicit call
	// ViaSyntax names the construct that made a std call when the source calls no API (Dart, §3).
	ViaSyntax string
}

// constructs says which node is the site of an implicit call of a kind listed in a
// row's implicit_calls. A kind is added here together with the template that needs it.
var constructs = map[string]func(ast.Node) bool{
	"tostring": func(n ast.Node) bool { _, ok := n.(*ast.CallExpr); return ok }, // the std call that formats
	// a method or function of the fixture that a std function calls back (errors.Is calling Is and Unwrap, sort.Slice calling its comparator)
	"std-callback": func(n ast.Node) bool { _, ok := n.(*ast.CallExpr); return ok },
	"range-func":   func(n ast.Node) bool { _, ok := n.(*ast.RangeStmt); return ok }, // the loop calling the iterator
	"go":           func(n ast.Node) bool { _, ok := n.(*ast.GoStmt); return ok },    // the go statement that starts the goroutine
	// the runtime runs deferred calls where the function exits: a return statement, the
	// closing brace of a function declaration, or the panic call that starts unwinding
	"defer": func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ReturnStmt, *closeBrace:
			return true
		case *ast.CallExpr:
			id, ok := x.Fun.(*ast.Ident)
			return ok && id.Name == "panic"
		}
		return false
	},
}

// closeBrace is the closing brace of a function declaration, as a node of its own.
type closeBrace struct{ pos token.Pos }

func (c *closeBrace) Pos() token.Pos { return c.pos }
func (c *closeBrace) End() token.Pos { return c.pos + 1 }

// calls reports whether the call expression calls the function named name (the last
// word of a callee id "file:line:col Name", or its method part).
func calls(c *ast.CallExpr, callee string) bool {
	name := callee[strings.LastIndex(callee, " ")+1:]
	name = name[strings.LastIndex(name, ".")+1:]
	switch f := c.Fun.(type) {
	case *ast.Ident:
		if f.Obj != nil && f.Obj.Kind != ast.Fun {
			return true // a function variable: its name says nothing about the callee
		}
		return f.Name == name
	case *ast.SelectorExpr:
		return f.Sel.Name == name
	}
	return true // a call through a value (f(), a closure): the name says nothing
}

func isRT(c *ast.CallExpr) bool {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && x.Name == "rt"
}

// Resolve restores the column of every edge from the fixture source and classifies it.
//
// An edge is explicit when the immediate caller is the fixture (no via) and its line
// holds exactly one call expression of that callee's name (rt.* not counted); its column is that call's
// start (its line is the one of its opening parenthesis). Every other edge is implicit: its line must hold exactly one construct of a
// kind in kinds, and its column is that construct's start. Zero or several candidates
// fail, so does a listed kind that no edge uses (§2.3, checked both ways).
func Resolve(src []byte, kinds []string, edges []Edge) ([]Resolved, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		return nil, err
	}
	for _, k := range kinds {
		if constructs[k] == nil {
			return nil, fmt.Errorf("implicit_calls: unknown kind %q", k)
		}
	}
	byLine := map[int][]ast.Node{}
	deferred := map[*ast.CallExpr]bool{}
	started := map[*ast.CallExpr]bool{}
	defers := map[int][]*ast.DeferStmt{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.DeferStmt:
			if !isRT(x.Call) { // not the generator's marker rt.S
				deferred[x.Call] = true // it runs at the exit, so the line holds no such call
				l := fset.Position(x.Pos()).Line
				defers[l] = append(defers[l], x)
			}
			return true
		case *ast.GoStmt:
			started[x.Call] = true // runs in the new goroutine: the line holds no such call
		case *ast.CallExpr:
			if isRT(x) || deferred[x] || started[x] {
				return true
			}
			// The runtime reports the line of the opening parenthesis, which is not the line
			// the call starts on when its callee is a function literal: func() {...}(1).
			l := fset.Position(x.Lparen).Line
			byLine[l] = append(byLine[l], n)
			return true
		case *ast.RangeStmt, *ast.ReturnStmt:
		case *ast.FuncDecl:
			if x.Body != nil {
				cb := &closeBrace{x.Body.Rbrace}
				l := fset.Position(cb.Pos()).Line
				byLine[l] = append(byLine[l], cb)
			}
			return true
		default:
			return true
		}
		l := fset.Position(n.Pos()).Line
		byLine[l] = append(byLine[l], n)
		return true
	})
	var out []Resolved
	used := map[string]bool{}
	for _, e := range edges {
		r := Resolved{Edge: e}
		at := fmt.Sprintf("%s (site fixture.go:%d)", e.Callee, e.Line)
		var cand []ast.Node
		if e.Via == "" && e.Stmt == 0 {
			for _, n := range byLine[e.Line] {
				if c, ok := n.(*ast.CallExpr); ok && calls(c, e.Callee) {
					cand = append(cand, n)
				}
			}
		}
		if len(cand) == 0 {
			r.Implicit = true
			var ks []string
			for _, k := range kinds {
				if (k == "defer") != (e.Stmt != 0) {
					continue // only a deferred call is the "defer" kind, and every one has its statement
				}
				for _, n := range byLine[e.Line] {
					if constructs[k](n) {
						cand, ks = append(cand, n), append(ks, k)
					}
				}
			}
			if len(cand) == 1 {
				r.Kind = ks[0]
				used[r.Kind] = true
			} else if len(cand) == 0 {
				return nil, fmt.Errorf("%s: an observed implicit call with no construct of a listed implicit_calls kind %v on its line", at, kinds)
			}
		}
		if len(cand) != 1 {
			return nil, fmt.Errorf("%s: %d candidate constructs on the line, need exactly one", at, len(cand))
		}
		r.Line, r.Col = fset.Position(cand[0].Pos()).Line, fset.Position(cand[0].Pos()).Column // the node's own line: the edge's is the parenthesis's
		if e.Via != "" {                                                                       // from the source, never from the stack frames (§2.3)
			if r.ViaEntry, err = goViaEntry(f, cand[0]); err != nil {
				return nil, fmt.Errorf("%s: %w", at, err)
			}
		}
		if e.Stmt != 0 {
			if len(defers[e.Stmt]) != 1 {
				return nil, fmt.Errorf("%s: %d defer statements on line %d, need exactly one", at, len(defers[e.Stmt]), e.Stmt)
			}
			r.StmtCol = fset.Position(defers[e.Stmt][0].Pos()).Column
		}
		out = append(out, r)
	}
	var missing []string
	for _, k := range kinds {
		if !used[k] {
			missing = append(missing, k)
		}
	}
	if sort.Strings(missing); len(missing) > 0 {
		return nil, fmt.Errorf("implicit_calls %v listed but not observed", missing)
	}
	return out, nil
}
