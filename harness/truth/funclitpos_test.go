package truth

import (
	"bufio"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var funcLitID = regexp.MustCompile(`^(.+):(\d+):(\d+) func-lit$`)

// Every `"<pos> func-lit"` id of the committed Go fixtures (in rt.P / rt.PB, and in the call
// truth) names the position of the `func` keyword of a function literal of that file. A
// column that drifts (a probe inserted on the line moves what follows it) fails here.
func TestFuncLitIDsNameTheFuncKeyword(t *testing.T) {
	dirs, err := filepath.Glob("../../fixtures/go/*")
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no Go fixtures: %v", err)
	}
	checked := 0
	for _, dir := range dirs {
		id := filepath.Base(dir)
		lits := map[string]map[string]bool{} // file (relative to the fixture directory) -> "line:col" of its function literals
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || filepath.Base(p) == "main.go" {
				return err
			}
			rel, _ := filepath.Rel(dir, p)
			rel = filepath.ToSlash(rel)
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			set := map[string]bool{}
			lits[rel] = set
			ast.Inspect(f, func(n ast.Node) bool {
				if l, ok := n.(*ast.FuncLit); ok {
					pos := fset.Position(l.Pos())
					set[strconv.Itoa(pos.Line)+":"+strconv.Itoa(pos.Column)] = true
				}
				return true
			})
			// the ids written in the file
			ast.Inspect(f, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok || len(c.Args) != 1 {
					return true
				}
				if s, ok := c.Args[0].(*ast.BasicLit); ok && s.Kind == token.STRING {
					if v, err := strconv.Unquote(s.Value); err == nil {
						checkFuncLitID(t, id, lits, rel, v, "rt.P in "+rel)
						checked++
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		fh, err := os.Open("../../truth/go/" + id + ".calls.jsonl")
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			var e struct{ Callee string }
			if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
				t.Fatal(err)
			}
			checkFuncLitID(t, id, lits, "", e.Callee, "the call truth")
			checked++
		}
		fh.Close()
	}
	if checked == 0 {
		t.Fatal("no id checked")
	}
}

// checkFuncLitID checks one id; file is the file it must be in ("" when the id says it).
func checkFuncLitID(t *testing.T, fixture string, lits map[string]map[string]bool, file, id, where string) {
	t.Helper()
	m := funcLitID.FindStringSubmatch(id)
	if m == nil {
		return // not a function literal
	}
	if file == "" {
		file = m[1]
	} else if m[1] != file {
		t.Errorf("%s: %s: %q names another file than %s", fixture, where, id, file)
		return
	}
	set, ok := lits[file]
	if !ok || !set[m[2]+":"+m[3]] {
		t.Errorf("%s: %s: %q is not the position of the func keyword of a function literal in %s", fixture, where, id, file)
	}
}
