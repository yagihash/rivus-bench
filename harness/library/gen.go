package library

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// Dir is the tree of a language below the root: library/<lang>/{fixtures,users}.
func Dir(root, lang string) string { return filepath.Join(root, "library", lang) }

// trees are the directories of Dir that the generator owns: what it does not write there it removes.
var trees = []string{"fixtures", "users"}

// Generate renders the fixtures of the plan of lang and their users' programs: the files by path relative to the root. With an empty plan
// and no table it renders nothing.
func Generate(root, lang string) (map[string][]byte, []string) {
	if lang != "go" {
		return nil, []string{fmt.Sprintf("library: no generator for -lang %q yet", lang)}
	}
	cells := PlanFor(lang)
	tables, errs := load(root, lang, cells)
	if len(errs) > 0 {
		return nil, errs
	}
	files := map[string][]byte{}
	if len(cells) == 0 {
		return files, nil
	}
	goVersion, err := readGoVersion(root)
	if err != nil {
		return nil, []string{err.Error()}
	}
	for _, c := range cells {
		fixture, user, ferrs := renderGo(goVersion, c, tables[c.Way])
		for _, m := range ferrs {
			errs = append(errs, c.ID()+": "+m)
		}
		for i, tree := range []map[string][]byte{fixture, user} {
			for n, b := range tree {
				files[filepath.Join("library", lang, trees[i], c.ID(), n)] = b
			}
		}
	}
	return files, errs
}

// Write makes the trees of lang hold the generated files and nothing else. A file that is already as generated is not touched.
func Write(root, lang string, files map[string][]byte) error {
	for _, tree := range trees {
		dir := filepath.Join(Dir(root, lang), tree)
		var stale, dirs []string
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if p == dir && os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if d.IsDir() {
				dirs = append(dirs, p)
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if _, ok := files[rel]; !ok {
				stale = append(stale, p)
			}
			return err
		})
		if err != nil {
			return err
		}
		for _, p := range stale {
			if err := os.Remove(p); err != nil {
				return err
			}
		}
		for _, p := range slices.Backward(dirs) {
			_ = os.Remove(p) // fails when it has something in it
		}
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		to := filepath.Join(root, p)
		if old, err := os.ReadFile(to); err == nil && bytes.Equal(old, files[p]) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(to, files[p], 0o644); err != nil {
			return err
		}
	}
	return nil
}
