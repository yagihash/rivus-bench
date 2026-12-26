package ptake

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The reason, data_dependent and via (the source of the edges of hops) of a program row are written by people (docs/SPEC.md §8).
// This file holds the check of them, and of flow, across languages: a Dart or Rust row agrees with the Go row of the
// same program and id, or testdata/lang_diffs.json says why it does not.

// knownDiff is an entry of testdata/lang_diffs.json: rows of one program and language whose field differs from Go's, for one reason.
type knownDiff struct {
	Program string   `json:"program"`
	Lang    string   `json:"lang"`
	Field   string   `json:"field"` // flow, reason, data_dependent or edges
	Why     string   `json:"why"`
	Rows    []string `json:"rows"` // row ids: scenario--source--sink
}

// diff is one field of one row that differs from Go's.
type diff struct{ program, lang, row, field string }

func (d diff) String() string {
	return fmt.Sprintf("%s %s %s: %s", d.lang, d.program, d.row, d.field)
}

type truthRow struct {
	ID            string `json:"id"`
	Flow          bool   `json:"flow"`
	Reason        string `json:"reason"`
	DataDependent bool   `json:"data_dependent"`
	Hops          []struct {
		Edge string `json:"edge"`
	} `json:"hops"`
}

func (r truthRow) edges() []string {
	var out []string
	for _, h := range r.Hops {
		out = append(out, h.Edge)
	}
	return out
}

// differingFields names the fields in which a row differs from the Go row of the same id.
func differingFields(want, got truthRow) []string {
	var out []string
	if want.Flow != got.Flow {
		out = append(out, "flow")
	}
	if !want.Flow && !got.Flow && want.Reason != got.Reason {
		out = append(out, "reason")
	}
	if want.DataDependent != got.DataDependent {
		out = append(out, "data_dependent")
	}
	if want.Flow && got.Flow && !slices.Equal(want.edges(), got.edges()) {
		out = append(out, "edges")
	}
	return out
}

func readTruth(path string) (map[string]truthRow, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rows := map[string]truthRow{}
	for line := range bytes.Lines(b) {
		var r truthRow
		if err := json.Unmarshal(line, &r); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		rows[r.ID] = r
	}
	return rows, nil
}

// compared counts the rows of a language that have a Go row of the same id, and those that have none.
type compared struct{ rows, notInGo int }

// compareWithGo reads the committed flow truth of every program under root and returns the differences from Go.
func compareWithGo(root string) ([]diff, map[string]compared, error) {
	var diffs []diff
	counts := map[string]compared{}
	for _, lang := range []string{"dart", "rust"} {
		files, err := filepath.Glob(filepath.Join(root, "programs", lang, "truth", "*.flow.jsonl"))
		if err != nil {
			return nil, nil, err
		}
		for _, file := range files {
			program := strings.TrimSuffix(filepath.Base(file), ".flow.jsonl")
			rows, err := readTruth(file)
			if err != nil {
				return nil, nil, err
			}
			goRows, err := readTruth(filepath.Join(root, "programs", "go", "truth", program+".flow.jsonl"))
			if err != nil {
				return nil, nil, err
			}
			c := counts[lang]
			for id, r := range rows {
				want, ok := goRows[id]
				if !ok {
					c.notInGo++
					continue
				}
				c.rows++
				for _, field := range differingFields(want, r) {
					diffs = append(diffs, diff{program, lang, id, field})
				}
			}
			counts[lang] = c
		}
	}
	return diffs, counts, nil
}

// readKnownDiffs reads the list of known differences and returns each row and field it names.
func readKnownDiffs(b []byte) ([]diff, error) {
	var entries []knownDiff
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&entries); err != nil {
		return nil, err
	}
	var out []diff
	seen := map[diff]bool{}
	for _, e := range entries {
		if !slices.Contains([]string{"flow", "reason", "data_dependent", "edges"}, e.Field) || e.Why == "" || len(e.Rows) == 0 {
			return nil, fmt.Errorf("entry %s %s %q: want a field of flow, reason, data_dependent or edges, a why and rows", e.Lang, e.Program, e.Field)
		}
		for _, row := range e.Rows {
			d := diff{e.Program, e.Lang, row, e.Field}
			if seen[d] {
				return nil, fmt.Errorf("%s is listed twice", d)
			}
			seen[d] = true
			out = append(out, d)
		}
	}
	return out, nil
}

// unexplained returns a line for each difference that is not listed and for each listed one that is no longer there.
func unexplained(found, listed []diff) []string {
	var out []string
	for _, d := range found {
		if !slices.Contains(listed, d) {
			out = append(out, d.String()+" differs from Go and is not in testdata/lang_diffs.json")
		}
	}
	for _, d := range listed {
		if !slices.Contains(found, d) {
			out = append(out, d.String()+" is in testdata/lang_diffs.json but does not differ from Go")
		}
	}
	slices.Sort(out)
	return out
}

func TestProgramRowsAgreeWithGo(t *testing.T) {
	b, err := os.ReadFile("testdata/lang_diffs.json")
	if err != nil {
		t.Fatal(err)
	}
	listed, err := readKnownDiffs(b)
	if err != nil {
		t.Fatal(err)
	}
	found, counts, err := compareWithGo("../../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"dart", "rust"} {
		c := counts[lang]
		if c.rows == 0 {
			t.Errorf("%s: no row compared", lang)
		}
		t.Logf("%s: %d rows compared with Go, %d not in Go", lang, c.rows, c.notInGo)
	}
	for _, p := range unexplained(found, listed) {
		t.Error(p)
	}
}

func TestCompareWithGo(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"programs/go/truth/p.flow.jsonl": `{"id":"s--a--x","flow":false,"reason":"overwritten"}
{"id":"s--b--x","flow":true,"hops":[{"edge":"chan-send"}]}
{"id":"s--c--x","flow":false,"reason":"dead-branch","data_dependent":true}
{"id":"s--e--x","flow":true,"hops":[{"edge":"chan-send"}]}
`,
		"programs/dart/truth/p.flow.jsonl": `{"id":"s--a--x","flow":false,"reason":"other-request"}
{"id":"s--b--x","flow":true,"hops":[{"edge":"stream-add"}]}
{"id":"s--c--x","flow":false,"reason":"dead-branch"}
{"id":"s--d--x","flow":false,"reason":"sanitised"}
{"id":"s--e--x","flow":false,"reason":"overwritten"}
`,
	})
	found, counts, err := compareWithGo(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := counts["dart"]; got != (compared{rows: 4, notInGo: 1}) {
		t.Errorf("counts = %+v", got)
	}
	reason := diff{"p", "dart", "s--a--x", "reason"}
	edges := diff{"p", "dart", "s--b--x", "edges"}
	dd := diff{"p", "dart", "s--c--x", "data_dependent"}
	flow := diff{"p", "dart", "s--e--x", "flow"}
	if got := unexplained(found, []diff{reason, edges, dd, flow}); len(got) != 0 {
		t.Errorf("all listed: %q", got)
	}
	got := unexplained(found, []diff{reason, dd, flow})
	want := []string{"dart p s--b--x: edges differs from Go and is not in testdata/lang_diffs.json"}
	if !slices.Equal(got, want) {
		t.Errorf("unlisted difference: %q, want %q", got, want)
	}
	got = unexplained(found, []diff{reason, edges, dd, flow, {"p", "dart", "s--d--x", "reason"}})
	want = []string{"dart p s--d--x: reason is in testdata/lang_diffs.json but does not differ from Go"}
	if !slices.Equal(got, want) {
		t.Errorf("stale entry: %q, want %q", got, want)
	}
	got = unexplained(found, []diff{reason, edges, dd})
	want = []string{"dart p s--e--x: flow differs from Go and is not in testdata/lang_diffs.json"}
	if !slices.Equal(got, want) {
		t.Errorf("unlisted flow: %q, want %q", got, want)
	}
}
