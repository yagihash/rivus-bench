package truth

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/wrap"
)

// Edge is one observed (site, callee) of a fixture; Line is the site's line.
type Edge struct {
	File     string // the file of the site, when it is not the fixture's own file (the combos set: a part file, another library); "" otherwise
	Line     int
	Col      int // the site's column when the driver reports it (Dart), else 0
	Callee   string
	Via      string
	ViaEntry string
	Setter   bool   // Dart: the callee is declared `set name(...)`, told apart from a getter of the same name
	ForIn    bool   // Dart: the site is the iterable of a for-in loop
	Ctor     string // Dart: the constructor that makes an implicit super() call, whose site the harness restores from the source
	Stmt     int    // line of the statement that caused an implicit call (Go `defer`, Dart `late` declaration), else 0
	Init     bool   // Go: made by the package initialization (a `func init()` has Line 0, a package-level var initializer has its line)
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
	// a function of the fixture that a dependency calls; the site is the call of the fixture that entered the dependency, and the
	// runtime says who called (via "dep"). Only this kind claims such a call, and it claims no other.
	"dep-callback": func(n ast.Node) bool { _, ok := n.(*ast.CallExpr); return ok },
	"range-func":   func(n ast.Node) bool { _, ok := n.(*ast.RangeStmt); return ok }, // the loop calling the iterator
	"go":           func(n ast.Node) bool { _, ok := n.(*ast.GoStmt); return ok },    // the go statement that starts the goroutine
	// the runtime runs deferred calls where the function exits: a return statement, the
	// closing brace of a function declaration, or the panic or runtime.Goexit call that
	// starts unwinding
	"defer": func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ReturnStmt, *closeBrace:
			return true
		case *ast.CallExpr:
			if id, ok := x.Fun.(*ast.Ident); ok {
				return id.Name == "panic"
			}
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				return false
			}
			pkg, ok := sel.X.(*ast.Ident)
			return ok && pkg.Name == "runtime" && sel.Sel.Name == "Goexit"
		}
		return false
	},
}

// varInit is a call in the initializer of a package-level var (outside any function
// literal), and the specification it initializes: the package initialization runs it, in
// the order the initialization dependencies give, not where the source puts it.
type varInit struct {
	*ast.CallExpr
	spec *ast.ValueSpec
}

// initKinds are the implicit-call kinds of the package initialization, told from the
// others by the edge being Init.
var initKinds = map[string]bool{"init-func": true, "var-init": true, "import-init": true}

// initCallee is the id of a func init(): file, line, column.
var initCallee = regexp.MustCompile(`^(\S+\.go):(\d+):(\d+) init$`)

func init() {
	// init-func: the runtime runs a `func init()` before main; no call stands in the source,
	// so its site is its own declaration (the id of the callee has the position). var-init:
	// a call in a package-level var initializer is made by the package initialization.
	// import-init: the same for an imported package of the fixture, whose site is the import.
	constructs["init-func"] = func(ast.Node) bool { return false }
	constructs["import-init"] = constructs["init-func"]
	constructs["var-init"] = func(n ast.Node) bool { _, ok := n.(*varInit); return ok }
}

// closeBrace is the closing brace of a function declaration, as a node of its own.
type closeBrace struct{ pos token.Pos }

func (c *closeBrace) Pos() token.Pos { return c.pos }
func (c *closeBrace) End() token.Pos { return c.pos + 1 }

// calls reports whether the call expression calls the function named name (the last
// word of a callee id "file:line:col Name", or its method part).
func calls(c *ast.CallExpr, callee string, fnFields map[string]bool) bool {
	name := callee[strings.LastIndex(callee, " ")+1:]
	name = name[strings.LastIndex(name, ".")+1:]
	switch f := c.Fun.(type) {
	case *ast.Ident:
		if f.Obj != nil && f.Obj.Kind != ast.Fun {
			return true // a function variable: its name says nothing about the callee
		}
		return f.Name == name
	case *ast.SelectorExpr:
		if fnFields[f.Sel.Name] {
			return true // a call of a func-typed field, s.fn(v): the field's name says nothing about the callee
		}
		return f.Sel.Name == name
	}
	return true // a call through a value (f(), a closure): the name says nothing
}

// NotObservedError is the failure of a Resolve whose listed implicit_calls kinds were not all observed. The resolved edges come back with
// it, for a combos take, which has no fixture() part and so accepts it.
type NotObservedError struct{ Kinds []string }

func (e *NotObservedError) Error() string {
	return fmt.Sprintf("implicit_calls %v listed but not observed", e.Kinds)
}

// Resolve restores the column of every edge from the fixture source and classifies it.
//
// An edge is explicit when the immediate caller is the fixture (no via) and its line
// holds exactly one call expression of that callee's name (rt.* not counted); its column is that call's
// start (its line is the one of its opening parenthesis). On a line with several calls the edge's line
// says which one made it (wrap.CallLines): that call is then the only call of the line that counts. Every
// other edge is implicit: its line must hold exactly one construct of a kind in kinds, and its column is
// that construct's start. Zero or several candidates fail, and so does a listed kind that no edge uses
// (§2.3, checked both ways).
func Resolve(src []byte, kinds []string, edges []Edge) ([]Resolved, error) {
	return resolveGo(src, kinds, edges, nil)
}

// funcFields are the names of the struct fields of a func type in the sources.
func funcFields(fset *token.FileSet, srcs ...[]byte) map[string]bool {
	out := map[string]bool{}
	for _, src := range srcs {
		f, err := parser.ParseFile(fset, "fixture.go", src, 0)
		if err != nil {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if st, ok := n.(*ast.StructType); ok {
				for _, fl := range st.Fields.List {
					if _, ok := fl.Type.(*ast.FuncType); ok {
						for _, nm := range fl.Names {
							out[nm.Name] = true
						}
					}
				}
			}
			return true
		})
	}
	return out
}

// resolveGo is Resolve with the func-typed field names of the other files of the program.
func resolveGo(src []byte, kinds []string, edges []Edge, others map[string]bool) ([]Resolved, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		return nil, err
	}
	fnFields := funcFields(token.NewFileSet(), src)
	for k := range others {
		fnFields[k] = true
	}
	for _, k := range kinds {
		if constructs[k] == nil {
			return nil, fmt.Errorf("implicit_calls: unknown kind %q", k)
		}
	}
	byLine := map[int][]ast.Node{}
	initCalls := map[*ast.CallExpr]*ast.ValueSpec{}
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
			for _, sp := range g.Specs {
				ast.Inspect(sp, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.FuncLit:
						return false // its calls are made by the function, not by the initialization
					case *ast.CallExpr:
						initCalls[x] = sp.(*ast.ValueSpec)
					}
					return true
				})
			}
		}
	}
	deferred := map[*ast.CallExpr]bool{}
	started := map[*ast.CallExpr]bool{}
	defers := map[int][]*ast.DeferStmt{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.DeferStmt:
			if !wrap.IsRT(x.Call) { // not the generator's marker rt.S
				deferred[x.Call] = true // it runs at the exit, so the line holds no such call
				l := fset.Position(x.Pos()).Line
				defers[l] = append(defers[l], x)
			}
			return true
		case *ast.GoStmt:
			started[x.Call] = true // runs in the new goroutine: the line holds no such call
		case *ast.CallExpr:
			if wrap.IsRT(x) || deferred[x] || started[x] {
				return true
			}
			// The runtime reports the line of the opening parenthesis, which is not the line
			// the call starts on when its callee is a function literal: func() {...}(1).
			l := fset.Position(x.Lparen).Line
			if sp := initCalls[x]; sp != nil {
				byLine[l] = append(byLine[l], &varInit{x, sp})
				return true
			}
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
	ownLine := map[int]*ast.CallExpr{} // the lines that the copy the take runs gives the calls of a shared line
	for c, l := range wrap.CallLines(fset, f) {
		ownLine[l] = c
	}
	// the call of a shared line that made each (callee, site): the truth names a call by where it starts, and the calls of
	// a chain x.f().f() start at one place
	type site struct {
		callee    string
		line, col int
		via       string
		stmt      int
	}
	madeBy := map[site]*ast.CallExpr{}
	var out []Resolved
	used := map[string]bool{}
	for _, e := range edges {
		r := Resolved{Edge: e}
		at := fmt.Sprintf("%s (site fixture.go:%d)", e.Callee, wrap.CommittedLine(e.Line))
		onLine := byLine[e.Line]
		if c := ownLine[e.Line]; c != nil {
			// the calls the line holds besides c did not make this edge; its other constructs stay candidates
			onLine = nil
			for _, n := range byLine[wrap.CommittedLine(e.Line)] {
				switch x := n.(type) {
				case *ast.CallExpr:
					if x != c {
						continue
					}
				case *varInit:
					if x.CallExpr != c {
						continue
					}
				}
				onLine = append(onLine, n)
			}
		}
		var cand []ast.Node
		if e.Init && e.Line == 0 { // a func init() with no call in the source
			m := initCallee.FindStringSubmatch(e.Callee)
			if m == nil {
				return nil, fmt.Errorf("%s: an init call with no fixture frame whose callee is not a func init", at)
			}
			r.Implicit, r.Kind = true, "init-func"
			r.Line, _ = strconv.Atoi(m[2])
			r.Col, _ = strconv.Atoi(m[3])
			if m[1] != "fixture.go" {
				// an imported package of the fixture: the cause is the import, found by the directory of the callee's file
				r.Kind = "import-init"
				var specs []*ast.ImportSpec
				for _, sp := range f.Imports {
					if p, _ := strconv.Unquote(sp.Path.Value); strings.HasSuffix(p, "/"+path.Dir(m[1])) {
						specs = append(specs, sp)
					}
				}
				if len(specs) != 1 {
					return nil, fmt.Errorf("%s: %d imports of the package %s, need exactly one", at, len(specs), path.Dir(m[1]))
				}
				p := fset.Position(specs[0].Pos())
				r.Line, r.Col = p.Line, p.Column
			}
			if !slices.Contains(kinds, r.Kind) {
				return nil, fmt.Errorf("%s: an observed %s call, and implicit_calls %v does not list it", at, r.Kind, kinds)
			}
			used[r.Kind] = true
			out = append(out, r)
			continue
		}
		if e.Via == "" && e.Stmt == 0 && !e.Init {
			for _, n := range onLine {
				if c, ok := n.(*ast.CallExpr); ok && calls(c, e.Callee, fnFields) {
					cand = append(cand, n)
				}
			}
		}
		if len(cand) == 0 {
			r.Implicit = true
			var ks []string
			for _, k := range kinds {
				if (k == "defer") != (e.Stmt != 0) || initKinds[k] != e.Init {
					continue // only a deferred call is the "defer" kind, and every one has its statement; only the package initialization makes the init kinds
				}
				if (k == "dep-callback") != (e.Via == "dep") {
					continue
				}
				for _, n := range onLine {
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
		if c := ownLine[e.Line]; c != nil {
			k := site{e.Callee, r.Line, r.Col, e.Via, e.Stmt}
			if prev := madeBy[k]; prev != nil && prev != c {
				return nil, fmt.Errorf("%s: two calls of it start at column %d, and one site cannot name both", at, r.Col)
			}
			madeBy[k] = c
		}
		if e.Via == "dep" {
			r.Via = "" // the kind says it: the row has no via (docs/SPEC.md §3)
		} else if e.Via != "" { // from the source, never from the stack frames (§2.3)
			if r.ViaEntry, err = goViaEntry(f, cand[0]); err != nil {
				return nil, fmt.Errorf("%s: %w", at, err)
			}
		}
		if v, ok := cand[0].(*varInit); ok {
			if !calls(v.CallExpr, e.Callee, fnFields) {
				return nil, fmt.Errorf("%s: the call on the line does not call it", at)
			}
			p := fset.Position(v.spec.Pos())
			r.Stmt, r.StmtCol = p.Line, p.Column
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
		return out, &NotObservedError{Kinds: missing}
	}
	return out, nil
}
