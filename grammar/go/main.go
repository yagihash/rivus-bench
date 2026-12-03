// Command go lists every syntax kind of go/ast: each exported struct type of
// the package that implements ast.Node (has a Pos method), one per line, sorted.
//
// Usage (from the repository root):
//
//	go run ./grammar/go > grammar/go/kinds.txt
package main

import (
	"fmt"
	"go/importer"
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

func write(w io.Writer) error {
	ks, err := kinds()
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, strings.Join(ks, "\n")+"\n")
	return err
}

func main() {
	if err := write(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
