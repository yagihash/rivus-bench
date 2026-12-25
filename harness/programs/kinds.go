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

	"github.com/yagihash/rivus-bench/harness/table"
)

// kindsJob is one program whose uses.kinds wait for the lister: Dart starts one process for all programs of a command.
type kindsJob struct {
	name  string
	kinds []string
	text  map[string][]byte
}

// checkKinds checks uses.kinds against the generated text: Go with go/ast, Dart with grammar/dart/bin/source_kinds.dart (the pinned
// analyzer). For Dart the check is deferred: it returns a job for checkDartKinds. Rust has no parser of the source in the harness: only
// the names are checked, against grammar/rust/kinds.txt under root; whether a kind is in the text is not, so its kinds stay a declared
// list (Meta.KindsFrom says so).
func checkKinds(root, lang, name string, m *Meta, files map[string][]byte) ([]string, *kindsJob) {
	ext := map[string]string{"go": ".go", "dart": ".dart", "rust": ".rs"}[lang]
	if ext == "" {
		return nil, nil
	}
	if len(m.Uses.Kinds) == 0 {
		return []string{"uses.kinds: empty (a program lists the syntax kinds it contains)"}, nil
	}
	if lang == "rust" {
		return checkRustKindNames(root, m.Uses.Kinds), nil
	}
	text := map[string][]byte{} // the program's own files, not the fakes
	for _, f := range m.Files {
		if strings.HasSuffix(f, ext) {
			text[f] = files[filepath.Join("programs", lang, name, f)]
		}
	}
	if lang == "dart" {
		return nil, &kindsJob{name, m.Uses.Kinds, text}
	}
	have, err := goKinds(text)
	return compareKinds(m.Uses.Kinds, have, err), nil
}

// checkRustKindNames: a program writes a kind as the part of a kinds.txt line (<chapter>.<Kind>) after the last dot.
func checkRustKindNames(root string, want []string) []string {
	lines, err := table.LoadKinds(filepath.Join(root, "grammar", "rust", "kinds.txt"))
	if err != nil {
		return []string{"uses.kinds: " + err.Error()}
	}
	have := map[string]bool{}
	for _, l := range lines {
		have[l[strings.LastIndex(l, ".")+1:]] = true
	}
	var errs []string
	for _, k := range want {
		if !have[k] {
			errs = append(errs, fmt.Sprintf("uses.kinds: %s is not a kind of grammar/rust/kinds.txt", k))
		}
	}
	return errs
}

func compareKinds(want, have []string, err error) []string {
	if err != nil {
		return []string{"uses.kinds: " + err.Error()}
	}
	var errs []string
	for _, k := range want {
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

// checkDartKinds runs the lister once on a copy of the files of all jobs in a temporary directory (the generated tree may not be
// written yet) and returns the problems by program name.
func checkDartKinds(root string, jobs []*kindsJob) (map[string][]string, error) {
	out := map[string][]string{}
	if len(jobs) == 0 {
		return out, nil
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "programs-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	args := []string{"run", "bin/source_kinds.dart"}
	for i, j := range jobs {
		d := filepath.Join(dir, fmt.Sprint(i))
		if err := os.Mkdir(d, 0o755); err != nil {
			return nil, err
		}
		var fs []string
		for f, b := range j.text {
			p := filepath.Join(d, f)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil { // a file in a subdirectory of the program (tool/gen.dart)
				return nil, err
			}
			if err := os.WriteFile(p, b, 0o644); err != nil {
				return nil, err
			}
			fs = append(fs, p)
		}
		sort.Strings(fs)
		args = append(append(args, fs...), "--")
	}
	cmd := exec.Command("dart", args...)
	cmd.Dir = filepath.Join(abs, "grammar", "dart")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("source_kinds.dart (run `dart pub get` in grammar/dart first): %w\n%s", err, stderr.String())
	}
	groups := strings.Split(stdout.String(), "--\n")
	if len(groups) != len(jobs)+1 {
		return nil, fmt.Errorf("source_kinds.dart printed %d groups for %d programs", len(groups)-1, len(jobs))
	}
	for i, j := range jobs {
		if e := compareKinds(j.kinds, strings.Fields(groups[i]), nil); len(e) > 0 {
			out[j.name] = e
		}
	}
	return out, nil
}
