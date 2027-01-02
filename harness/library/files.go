package library

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yagihash/rivus-bench/harness/truth"
)

// TruthDir is library/<lang>/truth.
func TruthDir(root, lang string) string { return filepath.Join(Dir(root, lang), "truth") }

// MetaPath is the record of the toolchain of the set.
func MetaPath(root, lang string) string { return filepath.Join(Dir(root, lang), "_meta.json") }

// WriteTruth writes the files of Take to library/<lang>/truth and removes the ones of a fixture that is gone. A file that is already as
// taken is not touched. With no tree it writes nothing: taking never creates the tree.
func WriteTruth(root, lang string, files map[string][]byte) error {
	if _, err := os.Stat(Dir(root, lang)); os.IsNotExist(err) {
		return nil
	}
	dir := TruthDir(root, lang)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if _, ok := files[e.Name()]; !ok && strings.HasSuffix(e.Name(), ".flow.jsonl") {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	for _, n := range slices.Sorted(maps.Keys(files)) {
		to := filepath.Join(dir, n)
		if old, err := os.ReadFile(to); err == nil && bytes.Equal(old, files[n]) {
			continue
		}
		if err := os.WriteFile(to, files[n], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Meta is the content of library/<lang>/_meta.json: the toolchain record of the base truth, and the fixtures and types of the set.
func Meta(root, lang string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(root, "truth", lang, "_meta.json"))
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	delete(m, "contexts")
	ids := []string{}
	for _, c := range PlanFor(lang) {
		ids = append(ids, c.ID())
	}
	m["fixtures"], m["types"] = ids, types
	return truth.Canon(m)
}

// CheckTree checks the tables, and that fixtures/ and users/ hold what a generation makes now and nothing else.
func CheckTree(root, lang string) []string {
	files, errs := Generate(root, lang)
	if len(errs) > 0 {
		return errs
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if b, err := os.ReadFile(filepath.Join(root, p)); err != nil || !bytes.Equal(b, files[p]) {
			errs = append(errs, filepath.ToSlash(p)+": is not what `harness gen-library` writes")
		}
	}
	for _, tree := range trees {
		dir := filepath.Join(Dir(root, lang), tree)
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if p == dir && os.IsNotExist(err) {
					return nil
				}
				return err
			}
			rel, err := filepath.Rel(root, p)
			if _, ok := files[rel]; !ok && !d.IsDir() {
				errs = append(errs, filepath.ToSlash(rel)+": no table makes this file")
			}
			return err
		})
		if err != nil {
			errs = append(errs, err.Error())
		}
	}
	return errs
}

// CheckTruth compares the committed tree with its truth, and builds and runs nothing: the tree is as generated (CheckTree), each fixture
// of the plan has its flow file with exactly the rows that its library's text gives (rows), there is no flow file of another, and a set
// with fixtures has its _meta.json. That the rows are true is what the take checks, by running.
func CheckTruth(root, lang string) []string {
	errs := CheckTree(root, lang)
	if len(errs) > 0 {
		return errs
	}
	want := map[string]bool{}
	for _, c := range PlanFor(lang) {
		name := c.ID() + ".flow.jsonl"
		want[name] = true
		expect, err := rows(root, lang, c.ID())
		if err != nil {
			errs = append(errs, c.ID()+": "+err.Error())
			continue
		}
		if b, err := os.ReadFile(filepath.Join(TruthDir(root, lang), name)); err != nil {
			errs = append(errs, c.ID()+": no flow file")
		} else if !bytes.Equal(b, expect) {
			errs = append(errs, c.ID()+": the flow file does not hold the rows of the fixture: take the truth again")
		}
	}
	ents, err := os.ReadDir(TruthDir(root, lang))
	if err != nil && !os.IsNotExist(err) {
		errs = append(errs, err.Error())
	}
	for _, e := range ents {
		if !want[e.Name()] {
			errs = append(errs, fmt.Sprintf("library/%s/truth/%q: is not the file of a fixture", lang, e.Name()))
		}
	}
	if len(want) > 0 {
		if _, err := os.Stat(MetaPath(root, lang)); err != nil {
			errs = append(errs, "library/"+lang+"/_meta.json: is not there")
		}
	}
	return errs
}
