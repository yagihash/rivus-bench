package truthdiff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// The kind "lists" is truth/dart/_bodiless_ctors.json and truth/<lang>/_meta.json;
// the kind "perf" is perf/<lang>/<shape>/<size>/{flow.jsonl,meta.json}.
func init() {
	Register(Kind{
		Name:           "lists",
		Read:           readLists,
		PositionFields: []string{"line", "col"},
	})
	Register(Kind{
		Name:           "perf",
		Read:           readPerf,
		Pair:           pairPerf,
		PositionFields: []string{"source", "sink"},
		VerdictFields:  []string{"flow", "implicit", "type", "sink_type"},
	})
}

func decodeObject(data []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	m := map[string]any{}
	err := dec.Decode(&m)
	return m, err
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func readLists(t Tree) ([]Row, error) {
	files, err := t.Files("truth/")
	if err != nil {
		return nil, err
	}
	var rows []Row
	for _, f := range files {
		parts := strings.Split(f.Path, "/")
		if len(parts) != 3 {
			continue
		}
		lang := parts[1]
		switch parts[2] {
		case "_meta.json":
			m, err := decodeObject(f.Data)
			if err != nil {
				return nil, fmt.Errorf("%s: %v", f.Path, err)
			}
			rows = append(rows, Row{Kind: "meta", Lang: lang, Key: lang, Fields: m})
		case "_bodiless_ctors.json":
			var recs []map[string]any
			dec := json.NewDecoder(bytes.NewReader(f.Data))
			dec.UseNumber()
			if err := dec.Decode(&recs); err != nil {
				return nil, fmt.Errorf("%s: %v", f.Path, err)
			}
			seen := map[string]bool{}
			for _, m := range recs {
				key := strings.Join([]string{lang, str(m, "fixture"), str(m, "kind"), str(m, "name"), str(m, "type")}, "/")
				if seen[key] {
					return nil, fmt.Errorf("%s: duplicate bodiless key %s", f.Path, key)
				}
				seen[key] = true
				rows = append(rows, Row{Kind: "bodiless", Lang: lang, Fixture: str(m, "fixture"), Key: key,
					Fields: map[string]any{"line": m["line"], "col": m["col"]}})
			}
		}
	}
	return rows, nil
}

// ToolchainInfo is what _meta.json says about the toolchain of a language.
type ToolchainInfo struct{ Toolchain, LangVersion string }

// ToolchainInfos returns the toolchain of each language of a tree (truth/<lang>/_meta.json).
func ToolchainInfos(t Tree) (map[string]ToolchainInfo, error) {
	rows, err := readLists(t)
	if err != nil {
		return nil, err
	}
	out := map[string]ToolchainInfo{}
	for _, r := range rows {
		if r.Kind == "meta" {
			var i ToolchainInfo
			i.Toolchain, _ = r.Fields["toolchain"].(string)
			i.LangVersion, _ = r.Fields["lang_version"].(string)
			out[r.Lang] = i
		}
	}
	return out, nil
}

// Toolchains returns the toolchain string of each language of a tree.
func Toolchains(t Tree) (map[string]string, error) {
	infos, err := ToolchainInfos(t)
	out := map[string]string{}
	for l, i := range infos {
		out[l] = i.Toolchain
	}
	return out, err
}

// FingerprintReader is a ToolchainReader whose value changes when the
// toolchain or the lang_version of a language changes.
type FingerprintReader struct{}

func (FingerprintReader) Toolchains(t Tree) (map[string]string, error) {
	infos, err := ToolchainInfos(t)
	out := map[string]string{}
	for l, i := range infos {
		out[l] = i.Toolchain + "|" + i.LangVersion
	}
	return out, err
}

func readPerf(t Tree) ([]Row, error) {
	files, err := t.Files("perf/")
	if err != nil {
		return nil, err
	}
	var rows []Row
	for _, f := range files {
		parts := strings.Split(f.Path, "/") // perf/<lang>/<shape>/<size>/<file>
		if len(parts) != 5 {
			continue
		}
		lang, prog := parts[1], parts[2]+"/"+parts[3]
		switch parts[4] {
		case "meta.json":
			m, err := decodeObject(f.Data)
			if err != nil {
				return nil, fmt.Errorf("%s: %v", f.Path, err)
			}
			rows = append(rows, Row{Kind: "perf-meta", Lang: lang, Fixture: prog, Key: lang + "/" + prog, Fields: m})
		case "flow.jsonl":
			recs, err := decodeLines(f.Data)
			if err != nil {
				return nil, fmt.Errorf("%s: %v", f.Path, err)
			}
			seen := map[string]bool{}
			for _, m := range recs {
				key := lang + "/" + prog + "/" + str(m, "id")
				if seen[key] {
					return nil, fmt.Errorf("%s: duplicate perf key %s", f.Path, key)
				}
				seen[key] = true
				if _, ok := m["type"]; !ok {
					m["type"] = "int" // docs/SPEC.md §5: an absent type is int
				}
				delete(m, "fixture")
				delete(m, "id")
				rows = append(rows, Row{Kind: "perf-flow", Lang: lang, Fixture: prog, Key: key, Fields: m})
			}
		}
	}
	return rows, nil
}

// pairPerf pairs the rows of the programs both trees have; a program on one
// side only is one added or removed change that carries its row count.
func pairPerf(k Kind, old, new []Row) []Change {
	count := func(rows []Row) (map[string]int, map[string]bool) {
		n, has := map[string]int{}, map[string]bool{}
		for _, r := range rows {
			p := r.Lang + "/" + r.Fixture
			has[p] = true
			if r.Kind == "perf-flow" {
				n[p]++
			}
		}
		return n, has
	}
	oldN, oldHas := count(old)
	newN, newHas := count(new)
	var out []Change
	keep := func(rows []Row, other map[string]bool) []Row {
		var s []Row
		for _, r := range rows {
			if other[r.Lang+"/"+r.Fixture] {
				s = append(s, r)
			}
		}
		return s
	}
	progs := func(has, other map[string]bool, n map[string]int, class string) {
		var names []string
		for p := range has {
			if !other[p] {
				names = append(names, p)
			}
		}
		sort.Strings(names)
		for _, p := range names {
			lang, prog, _ := strings.Cut(p, "/")
			c := Change{Kind: "perf", Class: class, Lang: lang, Fixture: prog, Key: p}
			rows := map[string]any{"rows": json.Number(fmt.Sprint(n[p]))}
			if class == Added {
				c.New = rows
			} else {
				c.Old = rows
			}
			out = append(out, c)
		}
	}
	progs(newHas, oldHas, newN, Added)
	progs(oldHas, newHas, oldN, Removed)
	return append(out, PairByKey(k, keep(old, newHas), keep(new, oldHas))...)
}
