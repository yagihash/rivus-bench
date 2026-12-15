package codegen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/pairs"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// TruthDir is codegen/<lang>/truth.
func TruthDir(root, lang string) string { return filepath.Join(Dir(root, lang), "truth") }

// MetaPath is the record of the toolchain of the set.
func MetaPath(root, lang string) string { return filepath.Join(Dir(root, lang), "_meta.json") }

// WriteTruth writes the files of Take to codegen/<lang>/truth and removes the ones of a fixture that is gone. With no tree it writes
// nothing: taking never creates the tree.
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
		if _, ok := files[e.Name()]; !ok && (strings.HasSuffix(e.Name(), ".flow.jsonl") || strings.HasSuffix(e.Name(), ".calls.jsonl")) {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	for _, n := range sortedKeys(files) {
		if err := os.WriteFile(filepath.Join(dir, n), files[n], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Meta is the content of codegen/<lang>/_meta.json: the toolchain record of the base truth, and the shapes of the set with their mechanisms.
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
	shapes := map[string][]string{}
	for _, p := range PlanFor(lang) {
		shapes[p.Shape] = p.Mechanisms
	}
	m["shapes"], m["types"], m["keys"] = shapes, Types, Keys
	return truth.Canon(m)
}

// CheckTruth checks the committed truth of the set: the tables and the fixtures (CheckTree), a flow and a calls file for each fixture and
// none for another, and in each flow file the rows of the units of the shape (a flow and a control for each) with the fields of the
// set, and no control that shares its (source, sink) with a flow row (the position-pair rule). The positions are checked against the
// source by the take.
func CheckTruth(root, lang string) []string {
	errs := CheckTree(root, lang)
	if len(errs) > 0 {
		return errs
	}
	tables, err := Load(TablesDir(root, lang))
	if err != nil {
		return []string{err.Error()}
	}
	want := map[string]bool{}
	for _, f := range Fixtures(lang, tables) {
		want[f.ID+".flow.jsonl"], want[f.ID+".calls.jsonl"] = true, true
		errs = append(errs, checkFlowFile(root, lang, f)...)
		if _, err := os.Stat(filepath.Join(TruthDir(root, lang), f.ID+".calls.jsonl")); err != nil {
			errs = append(errs, fmt.Sprintf("%s: no calls file", f.ID))
		}
	}
	ents, _ := os.ReadDir(TruthDir(root, lang))
	for _, e := range ents {
		if n := e.Name(); (strings.HasSuffix(n, ".flow.jsonl") || strings.HasSuffix(n, ".calls.jsonl")) && !want[n] {
			errs = append(errs, fmt.Sprintf("codegen/%s/truth/%s: no table makes this fixture", lang, n))
		}
	}
	sort.Strings(errs)
	return errs
}

func checkFlowFile(root, lang string, f Fixture) []string {
	b, err := os.ReadFile(filepath.Join(TruthDir(root, lang), f.ID+".flow.jsonl"))
	if err != nil {
		return []string{fmt.Sprintf("%s: no flow file", f.ID)}
	}
	var errs []string
	have := map[string]bool{}
	var prs []pairs.Row
	byID := map[string]Unit{}
	for _, u := range Units(f.Shape) {
		byID[RowID(u, true)], byID[RowID(u, false)] = u, u
	}
	for _, line := range bytes.Split(bytes.TrimSuffix(b, []byte("\n")), []byte("\n")) {
		var r Row
		d := json.NewDecoder(bytes.NewReader(line))
		d.DisallowUnknownFields()
		if err := d.Decode(&r); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", f.ID, err))
			continue
		}
		u, ok := byID[r.ID]
		if !ok || r.Fixture != f.ID || r.Shape != f.Shape || r.Mechanism != f.Variant.Name || r.Pair != PairID(f.ID, u) || r.Type != u.Type || r.Key != u.Key || r.Gen == "" || r.ID != RowID(u, r.Flow) {
			errs = append(errs, fmt.Sprintf("%s: the row %s has the fixture, shape, mechanism, pair, type, key, gen or id of another", f.ID, r.ID))
		}
		have[r.ID] = true
		prs = append(prs, pairs.Row{ID: r.ID, Pair: pairs.Pair{Source: r.Source, Sink: r.Sink}, Flow: r.Flow})
	}
	for id := range byID {
		if !have[id] {
			errs = append(errs, fmt.Sprintf("%s: no row %s", f.ID, id))
		}
	}
	if len(have) != len(prs) {
		errs = append(errs, fmt.Sprintf("%s: %d rows with %d ids", f.ID, len(prs), len(have)))
	}
	if err := pairs.Check(prs); err != nil {
		errs = append(errs, fmt.Sprintf("%s: %v", f.ID, err))
	}
	return errs
}
