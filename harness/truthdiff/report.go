package truthdiff

import (
	"bytes"
	"encoding/json"
	"io"
	"sort"
)

// SchemaVersion is the "schema" number of the JSON output.
const SchemaVersion = 1

// Report is what truth-diff prints.
type Report struct {
	Old, New string
	Kinds    []string // the kinds compared; the registry's when empty
	Changes  []Change

	Langs      []string          // the -lang filter; empty: all languages
	Toolchains map[string]string // language -> toolchain version, for the headers
	// OldToolchains and NewToolchains (Markdown): "Toolchains: unchanged" when equal.
	OldToolchains, NewToolchains map[string]ToolchainInfo
	NewFields                    []NewField        // new fields of a format (Markdown only)
	Digests                      map[string]string // kind -> digest of the new ref (Markdown only)
}

type kindSummary struct {
	Kind    string `json:"kind"`
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	Moved   int    `json:"moved"`
	Verdict int    `json:"verdict"`
	Fields  int    `json:"fields"`
}

type group struct {
	Kind      string                      `json:"kind"`
	Lang      string                      `json:"lang,omitempty"`
	Fixture   string                      `json:"fixture,omitempty"`
	Class     string                      `json:"class"`
	Reason    string                      `json:"reason,omitempty"`
	PR        int                         `json:"pr,omitempty"`
	Ambiguous bool                        `json:"ambiguous,omitempty"`
	PRs       []PRRef                     `json:"prs,omitempty"` // every PR that touched the files of the group
	Count     int                         `json:"count"`
	Keys      []string                    `json:"keys"`
	Fields    map[string]map[string][]any `json:"fields,omitempty"` // key -> field -> [old, new]
}

type jsonReport struct {
	Schema     int               `json:"schema"`
	Old        string            `json:"old"`
	New        string            `json:"new"`
	Lang       []string          `json:"lang,omitempty"`
	Toolchains map[string]string `json:"toolchains"`
	Summary    []kindSummary     `json:"summary"`
	Changes    []group           `json:"changes"`
}

// FilterLang keeps the changes of the given languages (all when none).
func FilterLang(cs []Change, langs ...string) []Change {
	if len(langs) == 0 {
		return cs
	}
	var out []Change
	for _, c := range cs {
		for _, l := range langs {
			if c.Lang == l {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// WriteJSON writes the deterministic JSON of a report: keys sorted, changes
// grouped by (kind, lang, fixture, class, reason), the groups sorted.
func WriteJSON(w io.Writer, r Report) error {
	kinds := r.Kinds
	if len(kinds) == 0 {
		kinds = Kinds()
	}
	rep := jsonReport{Schema: SchemaVersion, Old: r.Old, New: r.New, Lang: r.Langs, Toolchains: r.Toolchains, Summary: []kindSummary{}, Changes: []group{}}
	if rep.Toolchains == nil {
		rep.Toolchains = map[string]string{}
	}
	for _, k := range kinds {
		if kd, ok := registered(k); ok && kd.Optional && !hasKind(r.Changes, k) {
			continue
		}
		rep.Summary = append(rep.Summary, kindSummary{Kind: k})
	}
	type gk struct {
		kind, lang, fixture, class, reason string
		pr                                 int
		amb                                bool
	}
	groups := map[gk]*group{}
	var order []gk
	for _, c := range r.Changes {
		k := gk{c.Kind, c.Lang, c.Fixture, c.Class, c.Reason, c.PR, c.Ambiguous}
		g := groups[k]
		if g == nil {
			g = &group{Kind: c.Kind, Lang: c.Lang, Fixture: c.Fixture, Class: c.Class, Reason: c.Reason, PR: c.PR, Ambiguous: c.Ambiguous, Keys: []string{}}
			groups[k] = g
			order = append(order, k)
		}
		g.Count++
		for _, p := range c.PRs {
			dup := false
			for _, q := range g.PRs {
				dup = dup || q == p
			}
			if !dup {
				g.PRs = append(g.PRs, p)
			}
		}
		g.Keys = append(g.Keys, c.Key)
		if len(c.Old) > 0 || len(c.New) > 0 {
			if g.Fields == nil {
				g.Fields = map[string]map[string][]any{}
			}
			f := map[string][]any{}
			for n := range c.Old {
				f[n] = []any{c.Old[n], c.New[n]}
			}
			for n := range c.New {
				f[n] = []any{c.Old[n], c.New[n]}
			}
			g.Fields[c.Key] = f
		}
	}
	for i := range rep.Summary {
		s := &rep.Summary[i]
		for _, c := range r.Changes {
			if SummaryKind(c) != s.Kind {
				continue
			}
			switch c.Class {
			case Added:
				s.Added++
			case Removed:
				s.Removed++
			case Moved:
				s.Moved++
			case Verdict:
				s.Verdict++
			case Fields:
				s.Fields++
			}
		}
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		switch {
		case a.kind != b.kind:
			return a.kind < b.kind
		case a.lang != b.lang:
			return a.lang < b.lang
		case a.fixture != b.fixture:
			return a.fixture < b.fixture
		case a.class != b.class:
			return a.class < b.class
		case a.reason != b.reason:
			return a.reason < b.reason
		case a.pr != b.pr:
			return a.pr < b.pr
		}
		return !a.amb && b.amb
	})
	for _, k := range order {
		g := groups[k]
		sort.Strings(g.Keys)
		rep.Changes = append(rep.Changes, *g)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rep); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// hasKind reports whether a change is counted under the summary kind k.
func hasKind(cs []Change, k string) bool {
	for _, c := range cs {
		if SummaryKind(c) == k {
			return true
		}
	}
	return false
}
