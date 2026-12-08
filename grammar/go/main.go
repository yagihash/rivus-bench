// Command go lists every syntax kind of go/ast: each exported struct type of
// the package that implements ast.Node (has a Pos method), one per line, sorted.
//
// Usage (from the repository root):
//
//	go run ./grammar/go > grammar/go/kinds.txt
//	go run ./grammar/go -operators > grammar/go/operators.txt
//
// With -operators it prints instead the forms of the kinds that go/token splits: one line
// `BranchStmt <keyword>` or `BranchStmt <keyword>:label` per keyword of go/token
// and label presence that Go accepts (see branches), and one line
// `BinaryExpr <op>` or `UnaryExpr <op>` per operator the parser reads as that node (see exprOps).
//
// Why go/ast, and what the table does with it. The lister imports go/ast (through go/importer with the
// "source" compiler, and go/types) and lists every exported struct type in the package that has a Pos()
// method (that is, implements ast.Node): 58 types on go1.27.4. This avoids parsing go/ast source and depends
// on nothing outside the stdlib. It follows the toolchain: a new node in go/ast appears in the list
// automatically, and `go test ./grammar/go` fails when kinds.txt no longer matches. Not syntax a user
// writes, and recorded as n/a with a reason by the table: Comment, CommentGroup, Directive, File, Package,
// Object, BadDecl, BadExpr, BadStmt (the parser's error nodes), and FieldList / Field (parts of other kinds,
// covered by the kinds that contain them: struct types, signatures; these are structural n/a rows, see
// harness/table).
//
// Splits (the table records each, harness/table): BinaryExpr by operator class (arithmetic, comparison,
// short-circuit && / ||, shift, string +); UnaryExpr (&x, <-ch, -x / !x / ^x); CallExpr (function, method,
// interface method, func value / closure, builtin, type conversion, generic instantiation, defer / go
// operand); RangeStmt by ranged type (slice, array, pointer to array, string, map, channel, integer, func
// iterator); AssignStmt (=, :=, op=, tuple assignment, comma-ok forms); BranchStmt (break, continue, goto,
// fallthrough, each with and without label); CaseClause (expression switch / type switch); CommClause (send /
// receive / default); GenDecl (var, const with iota, type, import); FuncDecl (function / method / init);
// SelectorExpr (field, method value, method expression, promoted through embedding, package qualifier);
// TypeSpec (definition, alias, generic); IndexExpr (array / slice / map / string, generic instantiation);
// IncDecStmt; TypeAssertExpr (single value, comma-ok).
//
// operators.txt. One line per form of BranchStmt that Go accepts: `BranchStmt <keyword>` or
// `BranchStmt <keyword>:label`. For every keyword of go/token and with and without a label, the lister
// parses and type-checks a one-statement program and keeps the form when the node is a BranchStmt of that
// keyword and label presence. The table has one `split: machine` row per line (break, break-label, ...);
// check-grammar fails when they differ.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"slices"
	"sort"
	"strings"
)

// kinds returns the sorted syntax kinds of go/ast.
func kinds() ([]string, error) {
	fset := token.NewFileSet()
	pkg, err := importer.ForCompiler(fset, "source", nil).Import("go/ast")
	if err != nil {
		return nil, err
	}
	var out []string
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		tn, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || !tn.Exported() || tn.IsAlias() {
			continue
		}
		if _, ok := tn.Type().Underlying().(*types.Struct); !ok {
			continue
		}
		obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(tn.Type()), true, pkg, "Pos")
		if _, ok := obj.(*types.Func); ok {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}

// branchPrograms put one statement where every branch statement is allowed: in a
// switch case that is not the last (fallthrough), inside a for loop (break,
// continue), with a label on the loop when the statement names one (goto).
var branchPrograms = [2]string{
	"package p\nfunc f() { for { switch { case true: %s; default: } } }\n",
	"package p\nfunc f() { L: for { switch { case true: %s; default: } } }\n",
}

// branches returns the sorted forms of BranchStmt: for every keyword of
// go/token and with and without a label, the form is kept when the parser and
// the type checker accept a one-statement program and the node is a BranchStmt
// of that keyword with (or without) a label. So `goto` always has a label and
// `fallthrough` never has one, as the language says.
func branches() ([]string, error) {
	var out []string
	for tok := token.Token(0); tok <= token.TILDE; tok++ {
		kw := tok.String()
		if !token.IsKeyword(kw) {
			continue
		}
		for labeled := 0; labeled < 2; labeled++ {
			stmt := kw
			if labeled == 1 {
				stmt += " L"
			}
			src := fmt.Sprintf(branchPrograms[labeled], stmt)
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "p.go", src, 0)
			if err != nil {
				continue
			}
			if _, err := new(types.Config).Check("p", fset, []*ast.File{f}, nil); err != nil {
				continue
			}
			found := false
			ast.Inspect(f, func(n ast.Node) bool {
				if b, ok := n.(*ast.BranchStmt); ok && b.Tok == tok && (b.Label != nil) == (labeled == 1) {
					found = true
				}
				return true
			})
			if found {
				line := "BranchStmt " + kw
				if labeled == 1 {
					line += ":label"
				}
				out = append(out, line)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// exprPrograms put one operator where the parser reads a BinaryExpr or a UnaryExpr. `~` is
// a UnaryExpr only in a constraint, so it has a program of its own. The parser alone decides
// (the type checker rejects most of these programs, which is not the question).
var exprPrograms = [...]string{
	"package p\nvar _ = a %s b\n",
	"package p\nvar _ = %s a\n",
	"package p\ntype _ interface{ %s a }\n",
}

// exprOps returns the sorted lines `BinaryExpr <op>` and `UnaryExpr <op>`: for every
// operator of go/token, the kinds the parser reads it as in the programs above.
func exprOps() []string {
	var out []string
	for tok := token.Token(0); tok <= token.TILDE; tok++ {
		if !tok.IsOperator() {
			continue
		}
		for _, p := range exprPrograms {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "p.go", fmt.Sprintf(p, tok), 0)
			if err != nil {
				continue
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.BinaryExpr:
					if x.Op == tok {
						out = append(out, "BinaryExpr "+tok.String())
					}
				case *ast.UnaryExpr:
					if x.Op == tok {
						out = append(out, "UnaryExpr "+tok.String())
					}
				}
				return true
			})
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
}

func writeOperators(w io.Writer) error {
	bs, err := branches()
	if err != nil {
		return err
	}
	bs = append(bs, exprOps()...)
	sort.Strings(bs)
	_, err = io.WriteString(w, strings.Join(bs, "\n")+"\n")
	return err
}

func write(w io.Writer) error {
	ks, err := kinds()
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, strings.Join(ks, "\n")+"\n")
	return err
}

func main() {
	operators := flag.Bool("operators", false, "print the forms of BranchStmt, BinaryExpr and UnaryExpr instead of the kinds")
	flag.Parse()
	if *operators {
		if err := writeOperators(os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := write(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
