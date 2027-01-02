package library

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// The builds of the two programs of a Go fixture. Each stands wrapped copies in place of the committed files (go build -overlay) and
// builds in the committed module, with no workspace, no network and no toolchain download.

// mainName is what the committed main of the visible caller is called in the default program, whose own main is the driver.
const mainName = "benchMain"

// defaultVariant is the file of the default program that gives the driver its one variant. The runtime takes the frames of main.go as the
// fixture's, so that the calls below the committed main have a site (truth.CheckDriverCalls).
const defaultVariant = `package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func init() { rt.SetFixtureFile("main.go") }

var flowVariants = map[string]func(){"main": ` + mainName + `}
`

// wrapTree wraps every Go file below dir: the wrapped copies by the path of the committed file.
func wrapTree(dir string) (map[string][]byte, error) {
	out := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".go" {
			return err
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		w, _, err := wrap.Go(src)
		if err != nil {
			return fmt.Errorf("%s: wrap: %w", p, err)
		}
		out[p] = w
		return nil
	})
	return out, err
}

// goBuildUser builds users/<id>: its calls and the library are wrapped, its driver is not.
func goBuildUser(root, id, tmp string) (string, error) {
	files, err := wrapTree(filepath.Join(Dir(root, "go"), "fixtures", id))
	if err != nil {
		return "", err
	}
	dir := filepath.Join(Dir(root, "go"), "users", id)
	calls := filepath.Join(dir, "fixture.go")
	src, err := os.ReadFile(calls)
	if err != nil {
		return "", err
	}
	if files[calls], _, err = wrap.Go(src); err != nil {
		return "", fmt.Errorf("%s: wrap: %w", calls, err)
	}
	return goBuildOverlay(dir, ".", tmp, files)
}

// goBuildDefault builds the visible caller of fixtures/<id> with its main renamed, beside the driver of the axes set.
func goBuildDefault(root, id, tmp string) (string, error) {
	dir := filepath.Join(Dir(root, "go"), "fixtures", id)
	files, err := wrapTree(dir)
	if err != nil {
		return "", err
	}
	start := filepath.Join(dir, "start")
	main := filepath.Join(start, "main.go")
	if files[main], err = renameMain(files[main]); err != nil {
		return "", fmt.Errorf("%s: %w", main, err)
	}
	files[filepath.Join(start, "bench_driver.go")] = []byte(axes.GoDriver)
	files[filepath.Join(start, "bench_variant.go")] = []byte(defaultVariant)
	return goBuildOverlay(dir, "./start", tmp, files)
}

// renameMain is src with its function main named mainName.
func renameMain(src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "main.go", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == "main" {
			at := fset.PositionFor(fd.Name.Pos(), false).Offset
			return slices.Concat(src[:at], []byte(mainName), src[at+len("main"):]), nil
		}
	}
	return nil, fmt.Errorf("has no func main")
}

// goBuildOverlay builds the package pkg of the module in dir, with each file of files standing at its path.
func goBuildOverlay(dir, pkg, tmp string, files map[string][]byte) (string, error) {
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return "", err
	}
	replace := map[string]string{}
	for i, p := range slices.Sorted(maps.Keys(files)) {
		// a directory for each, so that the copy keeps the base name of its file
		to := filepath.Join(tmp, fmt.Sprint(i), filepath.Base(p))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(to, files[p], 0o644); err != nil {
			return "", err
		}
		replace[p] = to
	}
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": replace})
	if err != nil {
		return "", err
	}
	overlayPath := filepath.Join(tmp, "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0o644); err != nil {
		return "", err
	}
	bin := filepath.Join(tmp, "bin")
	cmd := exec.Command("go", "build", "-C", dir, "-buildvcs=false", "-mod=readonly", "-gcflags=all=-l", "-overlay", overlayPath, "-o", bin, pkg)
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=")
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, strings.TrimSpace(string(b)))
	}
	return bin, nil
}
