// Package repocheck holds checks of the repository's own source for rules that recur in reviews. It has stdlib only and no
// non-test code; each test says the rule it keeps.
package repocheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// root is the repository root: the test runs in harness/repocheck.
const root = "../.."

// goFiles lists the tracked .go files under dir (relative to the root), by package directory.
func goFiles(t *testing.T, dir string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".go") {
			out[filepath.Dir(p)] = append(out[filepath.Dir(p)], p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// unusedAllowed lists unexported functions that nothing calls on purpose ("<dir>.<name>", with the reason).
var unusedAllowed = map[string]string{}

// TestNoUnusedUnexportedFuncs: an unexported top-level function must be named somewhere in its package (tests count). A function
// that only its own body names (a recursion) is unused too. The match is by name (an identifier of the same name anywhere in the package),
// not by type: it does not use go/types, so a method or a local of the same name hides an unused function.
func TestNoUnusedUnexportedFuncs(t *testing.T) {
	for dir, files := range goFiles(t, "harness") {
		fset := token.NewFileSet()
		decls := map[string]*ast.FuncDecl{}
		uses := map[string]int{}
		for _, f := range files {
			af, err := parser.ParseFile(fset, f, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range af.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && !ast.IsExported(fd.Name.Name) && fd.Name.Name != "init" && fd.Name.Name != "main" {
					decls[fd.Name.Name] = fd
				}
			}
			// every identifier counts, except a function's own name at its declaration and a use inside its own body
			for _, d := range af.Decls {
				fd, isFn := d.(*ast.FuncDecl)
				ast.Inspect(d, func(n ast.Node) bool {
					id, ok := n.(*ast.Ident)
					if !ok {
						return true
					}
					if isFn && fd.Recv == nil && id == fd.Name {
						return true
					}
					if isFn && fd.Recv == nil && id.Name == fd.Name.Name {
						return true // a recursion is not a use
					}
					uses[id.Name]++
					return true
				})
			}
		}
		for name, fd := range decls {
			if uses[name] == 0 && unusedAllowed[filepath.ToSlash(dir)+"."+name] == "" {
				t.Errorf("%s: %s is unexported and nothing uses it: remove it", fset.Position(fd.Pos()), name)
			}
		}
	}
}

// listAllowed names, for a list that is written out in more than one place on purpose, the test that keeps the copies equal.
// The key is the list's elements joined by ",".
var listAllowed = map[string]string{
	// harness/gen/rust.go is in the Rust shared inputs hash, so folding the two copies into one variable waits for a task that takes Rust
	"sink,sink_string,source,source_string": "harness/gen/rust.go: the names of the runtime's flow functions, in the regexp map and in the import list",
}

// TestDuplicatedListsAreKeptEqual: a list of 4 or more string literals that is written out identically in 2 places of the
// non-test code is either one shared variable, or listed in listAllowed with the test that keeps the copies equal.
func TestDuplicatedListsAreKeptEqual(t *testing.T) {
	where := map[string][]string{}
	for _, files := range goFiles(t, "harness") {
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			fset := token.NewFileSet()
			af, err := parser.ParseFile(fset, f, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(af, func(n ast.Node) bool {
				cl, ok := n.(*ast.CompositeLit)
				if !ok || len(cl.Elts) < 4 {
					return true
				}
				at, ok := cl.Type.(*ast.ArrayType)
				if !ok {
					return true
				}
				if id, isID := at.Elt.(*ast.Ident); !isID || id.Name != "string" {
					return true
				}
				var els []string
				for _, e := range cl.Elts {
					bl, ok := e.(*ast.BasicLit)
					if !ok || bl.Kind != token.STRING {
						return true
					}
					s, _ := strconv.Unquote(bl.Value)
					els = append(els, s)
				}
				k := strings.Join(els, ",")
				where[k] = append(where[k], fset.Position(cl.Pos()).String())
				return true
			})
		}
	}
	for k, at := range where {
		if len(at) > 1 && listAllowed[k] == "" {
			sort.Strings(at)
			t.Errorf("the list [%s] is written out %d times (%s): share one variable, or name the test that keeps the copies equal in listAllowed", k, len(at), strings.Join(at, ", "))
		}
	}
}

// docRef is a path into docs/ that a tracked text file names.
var docRef = regexp.MustCompile(`\bdocs/[A-Za-z0-9_.\-/]*[A-Za-z0-9_]\.(?:md|json|txt)\b`)

// docAllowed lists the files that name a document that is gone, with the reason. A file of the Rust shared inputs hash cannot be
// edited without a full Rust take.
var docAllowed = map[string]string{
	"harness/truth/timings.go": "a comment; the file is in the Rust shared inputs hash, so the edit waits for a task that takes Rust",
}

// TestDocPathsResolve: every `docs/<file>` that a tracked file names exists, so removing a document fails here rather than in a test
// that reads it (the removed documents G*-PLAN.md, DESIGN.md and CI-TIME.md must not be named at all).
func TestDocPathsResolve(t *testing.T) {
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		testtool.Unavailable(t, "git ls-files: %v", err)
	}
	for _, f := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		switch filepath.Ext(f) {
		case ".go", ".md", ".sh", ".yml", ".yaml", ".tmpl":
		default:
			continue
		}
		if strings.HasPrefix(f, "fixtures/") || strings.Contains(f, "/fixtures/") || f == "CHANGELOG.md" {
			continue // generated, or a log of what was written then
		}
		if docAllowed[f] != "" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			continue // deleted in the work tree
		}
		for _, ref := range docRef.FindAllString(string(b), -1) {
			if _, err := os.Stat(filepath.Join(root, ref)); err != nil {
				t.Errorf("%s names %s, which does not exist", f, ref)
			}
		}
	}
}
