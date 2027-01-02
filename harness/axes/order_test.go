package axes

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The order of a run is forced (the comment of G in harness/rt/go): a body that starts a goroutine waits (a receive, a range over a
// channel, sync Wait) before it enters a function of the fixture. Otherwise the entry of that function and of the goroutine's function can come
// in either order, and the calls and activations of two runs differ. A function that returns without waiting leaves its goroutine to its
// caller. The statements are taken in source order.
func TestGoAxesWaitAfterGo(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(Dir(filepath.Join("..", ".."), "go"), "fixtures", "*"))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	checked := 0
	for _, dir := range dirs {
		paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		var files []*ast.File
		hasGo := false
		for _, p := range paths {
			src, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			f, err := parser.ParseFile(fset, p, src, 0)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
			ast.Inspect(f, func(n ast.Node) bool {
				_, ok := n.(*ast.GoStmt)
				hasGo = hasGo || ok
				return !hasGo
			})
		}
		if !hasGo {
			continue
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
		pkg, err := conf.Check("main", fset, files, info)
		if err != nil {
			t.Fatalf("%s: %v", filepath.Base(dir), err)
		}
		checked++
		for _, f := range early(fset, pkg, info, files) {
			t.Errorf("%s: %s: the order of the run is not forced after a go statement", filepath.Base(dir), f)
		}
	}
	if checked == 0 {
		t.Fatal("no fixture with a go statement was read")
	}
}

// early is the positions in fixture.go of the calls that enter a function of the fixture after a go statement with no wait between.
func early(fset *token.FileSet, pkg *types.Package, info *types.Info, files []*ast.File) []string {
	bodies := map[types.Object]*ast.BlockStmt{} // the functions of fixture.go: those with probes
	var decls, lits []*ast.BlockStmt
	for _, f := range files {
		if filepath.Base(fset.File(f.Pos()).Name()) != "fixture.go" {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				bodies[info.Defs[n.Name]] = n.Body
				decls = append(decls, n.Body)
			case *ast.FuncLit:
				lits = append(lits, n.Body)
			}
			return true
		})
	}

	var found []string
	leaves := map[types.Object]bool{} // the functions that return with a goroutine they have not waited for
	// walk returns whether body ends with a goroutine that nothing waited for.
	walk := func(body *ast.BlockStmt) bool {
		pending := false
		var stack []ast.Node
		ast.Inspect(body, func(n ast.Node) bool {
			if n != nil {
				if _, ok := n.(*ast.FuncLit); ok {
					return false // its own body
				}
				stack = append(stack, n)
				return true
			}
			// Nodes are handled after their children, as the arguments of a call are evaluated before it.
			n, stack = stack[len(stack)-1], stack[:len(stack)-1]
			switch n := n.(type) {
			case *ast.GoStmt:
				pending = true
			case *ast.UnaryExpr:
				if n.Op == token.ARROW {
					pending = false
				}
			case *ast.CallExpr:
				if len(stack) > 0 {
					if g, ok := stack[len(stack)-1].(*ast.GoStmt); ok && g.Call == n {
						return true // run by the new goroutine
					}
				}
				obj := callee(info, n)
				if fn, ok := obj.(*types.Func); ok && fn.Name() == "Wait" && fn.Pkg().Path() == "sync" {
					pending = false
					return true
				}
				if !enters(pkg, info, bodies, obj, n) {
					return true
				}
				if pending {
					found = append(found, fset.Position(n.Pos()).String())
				}
				pending = pending || leaves[obj]
			}
			// A range over a channel waits before its body.
			if len(stack) > 0 {
				if r, ok := stack[len(stack)-1].(*ast.RangeStmt); ok && r.X == n {
					if _, ok := info.Types[r.X].Type.Underlying().(*types.Chan); ok {
						pending = false
					}
				}
			}
			return true
		})
		return pending
	}
	for changed := true; changed; {
		changed = false
		for obj, b := range bodies {
			if !leaves[obj] && walk(b) {
				leaves[obj], changed = true, true
			}
		}
	}
	found = nil
	for _, b := range decls {
		walk(b)
	}
	// Who calls a function literal is not followed, so one must not leave its goroutine to its caller.
	for _, b := range lits {
		if walk(b) {
			found = append(found, fset.Position(b.Pos()).String()+" (a function literal that returns with no wait)")
		}
	}
	return found
}

// callee is what a call names, or nil for a call of another expression.
func callee(info *types.Info, c *ast.CallExpr) types.Object {
	switch f := ast.Unparen(c.Fun).(type) {
	case *ast.Ident:
		return info.Uses[f]
	case *ast.SelectorExpr:
		return info.Uses[f.Sel]
	}
	return nil
}

// enters reports whether a call may enter a function of the fixture: one declared in fixture.go, a function value or an interface method,
// or a function of another package that is given a function.
func enters(pkg *types.Package, info *types.Info, bodies map[types.Object]*ast.BlockStmt, obj types.Object, c *ast.CallExpr) bool {
	if tv := info.Types[c.Fun]; tv.IsType() || tv.IsBuiltin() {
		return false
	}
	fn, ok := obj.(*types.Func)
	if !ok {
		return true
	}
	if fn.Pkg() != pkg {
		return slices.ContainsFunc(c.Args, func(a ast.Expr) bool {
			_, ok := info.Types[a].Type.Underlying().(*types.Signature)
			return ok
		})
	}
	sig := fn.Type().(*types.Signature)
	return bodies[fn.Origin()] != nil || sig.Recv() != nil && types.IsInterface(sig.Recv().Type())
}
