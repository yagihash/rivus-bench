package truthdiff

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/coverage"
)

func init() {
	Register(Kind{
		Name:          "coverage",
		Read:          readCoverage,
		VerdictFields: []string{"state", "flow", "string"},
	})
}

// RowsOf builds the coverage table of a tree with the current harness and
// returns its rows keyed by id. A tree the harness cannot read is a WarnError.
func RowsOf(t Tree) ([]Row, error) {
	root, cleanup, err := materialize(t)
	if err != nil {
		return nil, &WarnError{err}
	}
	defer cleanup()
	data, err := coverage.RenderJSON(root)
	if err != nil {
		return nil, &WarnError{fmt.Errorf("coverage: %v", err)}
	}
	return rowsOfJSON(data)
}

// rowsOfJSON flattens a coverage.json into rows keyed by id.
func rowsOfJSON(data []byte) ([]Row, error) {
	var doc any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var rows []Row
	seen := map[string]bool{}
	var walk func(v any) error
	walk = func(v any) error {
		switch x := v.(type) {
		case []any:
			for _, e := range x {
				if err := walk(e); err != nil {
					return err
				}
			}
		case map[string]any:
			id, _ := x["id"].(string)
			_, hasKind := x["kind"]
			_, hasState := x["state"]
			// A G15 programs cell ("<lang>-prog-<name>") has no kind: it is a row of the coverage kind too.
			prog, _ := x["program"].(string)
			isProg := prog != "" && strings.HasPrefix(id, rowLang(id)+"-prog-")
			// A G24 axes cell ("<lang>-axis-<axis>--<variant>") has no kind either.
			axis, _ := x["axis"].(string)
			isAxis := axis != "" && strings.HasPrefix(id, rowLang(id)+"-axis-")
			// A G29 codegen cell ("<lang>-codegen-<shape>--<mechanism>") has none either.
			shape, _ := x["shape"].(string)
			isCodegen := shape != "" && strings.HasPrefix(id, rowLang(id)+"-codegen-")
			// A library cell ("<lang>-library-<way>--<placement>") has none either.
			way, _ := x["way"].(string)
			isLibrary := way != "" && strings.HasPrefix(id, rowLang(id)+"-library-")
			if id != "" && hasState && (hasKind || isProg || isAxis || isCodegen || isLibrary) {
				if seen[id] {
					return fmt.Errorf("duplicate coverage id %s", id)
				}
				seen[id] = true
				f := map[string]any{}
				for k, val := range x {
					// truth (the list of truth files) is not compared.
					if k != "id" && k != "truth" {
						f[k] = val
					}
				}
				fx, _ := x["fixture"].(string)
				if isProg {
					fx = "prog-" + prog
				}
				if isAxis { // only these fields are compared; the cell is of the fixture <axis>--<variant>, as its rows are
					g := map[string]any{}
					for _, n := range axisCellFields {
						if v, ok := f[n]; ok {
							g[n] = v
						}
					}
					f, fx = g, strings.TrimPrefix(id, rowLang(id)+"-axis-")
				}
				if isCodegen { // the same: the fields of axisCellFields, and the cell is of the fixture <shape>--<mechanism>
					g := map[string]any{}
					for _, n := range axisCellFields {
						if v, ok := f[n]; ok {
							g[n] = v
						}
					}
					f, fx = g, strings.TrimPrefix(id, rowLang(id)+"-codegen-")
				}
				if isLibrary { // the same: the cell is of the fixture <way>--<placement>
					g := map[string]any{}
					for _, n := range axisCellFields {
						if v, ok := f[n]; ok {
							g[n] = v
						}
					}
					f, fx = g, strings.TrimPrefix(id, rowLang(id)+"-library-")
				}
				ctx, _, isCombo := comboCoverage(id)
				if isCombo { // a G13 cell: only these fields are compared
					g := map[string]any{}
					for _, n := range comboFields {
						if v, ok := f[n]; ok {
							g[n] = v
						}
					}
					f = g
				}
				rows = append(rows, Row{Kind: "coverage", Lang: rowLang(id), Fixture: fx, Key: id, Fields: f, Ctx: ctx})
				return nil
			}
			keys := make([]string, 0, len(x)) // sorted: map order must not reach the rows
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if err := walk(x[k]); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(doc); err != nil {
		return nil, err
	}
	// Base rows first (file order), then the programs cells (the sort is stable: each group keeps the file order of coverage.json).
	isProgRow := func(r Row) bool { return strings.HasPrefix(r.Fixture, "prog-") }
	sort.SliceStable(rows, func(i, j int) bool { return !isProgRow(rows[i]) && isProgRow(rows[j]) })
	return rows, nil
}

// rowLang is the language of a row id, which is "<lang>-<fixture id>".
func rowLang(id string) string {
	for _, l := range coverage.Langs {
		if strings.HasPrefix(id, l.Lang+"-") {
			return l.Lang
		}
	}
	return ""
}

func readCoverage(t Tree) ([]Row, error) { return RowsOf(t) }

// materialize returns a directory with the whole tree: the root of a DirTree,
// or a git archive of a GitTree extracted to a temporary directory.
func materialize(t Tree) (string, func(), error) {
	switch x := t.(type) {
	case DirTree:
		return x.Root, func() {}, nil
	case GitTree:
		// From the top level: in a subdirectory git archive writes only that.
		top := x.Dir
		if b, err := exec.Command("git", "-C", x.Dir, "rev-parse", "--show-toplevel").Output(); err == nil {
			top = string(bytes.TrimSpace(b))
		}
		cmd := exec.Command("git", "-C", top, "archive", "--format=tar", x.Ref)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", nil, fmt.Errorf("git archive %s: %v: %s", x.Ref, err, stderr.String())
		}
		dir, err := os.MkdirTemp("", "truthdiff-coverage-")
		if err != nil {
			return "", nil, err
		}
		cleanup := func() { os.RemoveAll(dir) }
		if err := untar(out, dir); err != nil {
			cleanup()
			return "", nil, err
		}
		return dir, cleanup, nil
	}
	return "", nil, fmt.Errorf("coverage: cannot read a %T", t)
}

func untar(data []byte, dir string) error {
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || !filepath.IsLocal(h.Name) {
			continue
		}
		p := filepath.Join(dir, h.Name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
}
