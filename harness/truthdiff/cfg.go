package truthdiff

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func init() {
	Register(Kind{
		Name:           "cfg",
		Read:           readCfg,
		Pair:           pairCfg,
		PositionFields: []string{"func", "choice_sites"},
		VerdictFields:  []string{"runs"},
	})
}

// readCfg reads truth/<lang>/<fixture>.cfg.jsonl; the exact key is
// (lang, fixture, scope, func), the shape is (scope, func name without position).
// A run is (marks, end); d is ignored. runs is kept as a sorted list of runs.
func readCfg(t Tree) ([]Row, error) {
	files, err := t.Files("truth/")
	if err != nil {
		return nil, err
	}
	var rows []Row
	seen := map[string]bool{}
	for _, f := range files {
		parts := strings.Split(f.Path, "/")
		if len(parts) != 3 || !strings.HasSuffix(parts[2], ".cfg.jsonl") {
			continue
		}
		lang := parts[1]
		recs, err := decodeLines(f.Data)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", f.Path, err)
		}
		for _, m := range recs {
			fixture, _ := m["fixture"].(string)
			if fixture == "" {
				fixture = strings.TrimSuffix(parts[2], ".cfg.jsonl")
			}
			scope, _ := m["scope"].(string)
			fn, _ := m["func"].(string)
			key := strings.Join([]string{lang, fixture, scope, fn}, "/")
			if seen[key] {
				return nil, fmt.Errorf("%s: duplicate cfg key %s", f.Path, key)
			}
			seen[key] = true
			m["runs"] = normRuns(m["runs"])
			if modes, ok := m["modes"].(map[string]any); ok {
				for name, v := range modes {
					modes[name] = normRuns(v)
				}
			}
			// choices[].site is a position: it moves with the function.
			if cs, ok := m["choices"].([]any); ok {
				var sites []string
				for _, c := range cs {
					if cm, ok := c.(map[string]any); ok {
						sites = append(sites, fmt.Sprint(cm["site"]))
						delete(cm, "site")
					}
				}
				m["choice_sites"] = sites
			}
			delete(m, "fixture")
			delete(m, "scope")
			name := fn
			if i := strings.Index(fn, " "); i >= 0 {
				name = fn[i+1:]
			}
			rows = append(rows, Row{Kind: "cfg", Lang: lang, Fixture: fixture, Key: key,
				Shape: strings.Join([]string{lang, fixture, scope, name}, "/"), Fields: m})
		}
	}
	return rows, nil
}

// normRuns turns a list of runs into a sorted list of "marks|end" strings; d is ignored.
func normRuns(v any) []string {
	var runs []string
	rs, _ := v.([]any)
	for _, r := range rs {
		rm, _ := r.(map[string]any)
		marks, _ := rm["marks"].([]any)
		var ms []string
		for _, x := range marks {
			ms = append(ms, fmt.Sprint(x))
		}
		runs = append(runs, strings.Join(ms, ",")+"|"+fmt.Sprint(rm["end"]))
	}
	sort.Strings(runs)
	return runs
}

// funcPos returns the (line, col) of "file:line:col name" for numeric sorting.
func funcPos(r Row) (int, int) {
	fn, _ := r.Fields["func"].(string)
	p := strings.Split(strings.SplitN(fn, " ", 2)[0], ":")
	if len(p) < 3 {
		return 0, 0
	}
	l, _ := strconv.Atoi(p[len(p)-2])
	c, _ := strconv.Atoi(p[len(p)-1])
	return l, c
}

// pairCfg pairs by exact key, then the leftovers of a shape by rank when the
// old and new counts are equal; otherwise every unpaired old row is removed and every unpaired new row added, all ambiguous.
func pairCfg(k Kind, old, new []Row) []Change {
	oldBy := map[string]Row{}
	newBy := map[string]bool{}
	for _, o := range old {
		oldBy[o.Key] = o
	}
	var out []Change
	shapeOld, shapeNew := map[string][]Row{}, map[string][]Row{}
	for _, n := range new {
		newBy[n.Key] = true
		if o, ok := oldBy[n.Key]; ok {
			if c, ok := Compare(k, o, n); ok {
				out = append(out, runDelta(c, o, n))
			}
			continue
		}
		shapeNew[n.Shape] = append(shapeNew[n.Shape], n)
	}
	for _, o := range old {
		if !newBy[o.Key] {
			shapeOld[o.Shape] = append(shapeOld[o.Shape], o)
		}
	}
	shapes := map[string]bool{}
	for s := range shapeOld {
		shapes[s] = true
	}
	for s := range shapeNew {
		shapes[s] = true
	}
	shapeKeys := make([]string, 0, len(shapes))
	for s := range shapes {
		shapeKeys = append(shapeKeys, s)
	}
	sort.Strings(shapeKeys)
	for _, s := range shapeKeys {
		os, ns := shapeOld[s], shapeNew[s]
		byPos := func(r []Row) {
			sort.Slice(r, func(i, j int) bool {
				li, ci := funcPos(r[i])
				lj, cj := funcPos(r[j])
				return li < lj || (li == lj && ci < cj)
			})
		}
		byPos(os)
		byPos(ns)
		if len(os) == len(ns) {
			for i := range os {
				if c, ok := Compare(k, os[i], ns[i]); ok {
					out = append(out, runDelta(c, os[i], ns[i]))
				}
			}
			continue
		}
		amb := len(os) > 0 && len(ns) > 0
		for _, o := range os {
			out = append(out, Change{Kind: o.Kind, Class: Removed, Lang: o.Lang, Fixture: o.Fixture, Key: o.Key, Ambiguous: amb, Shape: s})
		}
		for _, n := range ns {
			out = append(out, Change{Kind: n.Kind, Class: Added, Lang: n.Lang, Fixture: n.Fixture, Key: n.Key, Ambiguous: amb, Shape: s})
		}
	}
	return out
}

// runDelta narrows a verdict change's runs to the runs removed (Old) and added (New),
// so that len(Old["runs"]) and len(New["runs"]) are the counts.
func runDelta(c Change, o, n Row) Change {
	if c.Class != Verdict {
		return c
	}
	or, _ := o.Fields["runs"].([]string)
	nr, _ := n.Fields["runs"].([]string)
	if fmt.Sprint(or) == fmt.Sprint(nr) {
		return c
	}
	count := map[string]int{}
	for _, r := range or {
		count[r]++
	}
	var added []string
	for _, r := range nr {
		if count[r] > 0 {
			count[r]--
		} else {
			added = append(added, r)
		}
	}
	var removed []string
	for _, r := range or {
		if count[r] > 0 {
			count[r]--
			removed = append(removed, r)
		}
	}
	c.Old["runs"], c.New["runs"] = removed, added
	return c
}
