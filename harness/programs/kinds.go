package programs

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// checkKinds checks uses.kinds against the generated text: Go with go/ast, Dart with grammar/dart/bin/source_kinds.dart (the pinned
// analyzer). Rust has no parser of the source in the harness: its kinds stay a declared list (Meta.KindsFrom says so).
func checkKinds(root, lang, name string, m *Meta, files map[string][]byte) []string {
	ext := map[string]string{"go": ".go", "dart": ".dart"}[lang]
	if ext == "" || len(m.Uses.Kinds) == 0 {
		return nil
	}
	text := map[string][]byte{} // the program's own files, not the fakes
	for _, f := range m.Files {
		if strings.HasSuffix(f, ext) {
			text[f] = files[filepath.Join("programs", lang, name, f)]
		}
	}
	var have []string
	var err error
	if lang == "go" {
		have, err = goKinds(text)
	} else {
		have, err = dartKinds(root, text)
	}
	if err != nil {
		return []string{"uses.kinds: " + err.Error()}
	}
	var errs []string
	for _, k := range m.Uses.Kinds {
		if !slices.Contains(have, k) {
			errs = append(errs, fmt.Sprintf("uses.kinds: %s is not in the program text", k))
		}
	}
	return errs
}

func goKinds(text map[string][]byte) ([]string, error) {
	set := map[string]bool{}
	fset := token.NewFileSet()
	for f, b := range text {
		af, err := parser.ParseFile(fset, f, b, 0)
		if err != nil {
			return nil, err
		}
		ast.Inspect(af, func(n ast.Node) bool {
			if n != nil {
				set[strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")] = true
			}
			return true
		})
	}
	var ks []string
	for k := range set {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks, nil
}

// dartKinds runs the lister on a copy of the files in a temporary directory, because the generated tree may not be written yet.
func dartKinds(root string, text map[string][]byte) ([]string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "programs-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	var args []string
	for f, b := range text {
		p := filepath.Join(dir, f)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return nil, err
		}
		args = append(args, p)
	}
	sort.Strings(args)
	cmd := exec.Command("dart", append([]string{"run", "bin/source_kinds.dart"}, args...)...)
	cmd.Dir = filepath.Join(abs, "grammar", "dart")
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("source_kinds.dart (run `dart pub get` in grammar/dart first): %w\n%s", err, stderr.String())
	}
	return strings.Fields(out.String()), nil
}
