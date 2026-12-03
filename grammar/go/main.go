// Command go lists every syntax kind of go/ast: each exported struct type of
// the package that implements ast.Node (has a Pos method), one per line, sorted.
//
// Usage (from the repository root):
//
//	go run ./grammar/go > grammar/go/kinds.txt
//	go run ./grammar/go -operators > grammar/go/operators.txt
//
// With -operators it prints instead the branch forms of BranchStmt, one line
// `BranchStmt <keyword>` or `BranchStmt <keyword>:label` per keyword of go/token
// and label presence that Go accepts (see branches).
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

func writeOperators(w io.Writer) error {
	bs, err := branches()
	if err != nil {
		return err
	}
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
	operators := flag.Bool("operators", false, "print the BranchStmt forms instead of the kinds")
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
