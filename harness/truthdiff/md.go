package truthdiff

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// maxShown is how many rows of a group are listed before the <details> block.
const maxShown = 10

// NewField is a field that is new in the format of a kind, with the value the
// old format implies: counted once per kind, not per row.
type NewField struct {
	Kind, Field, Value string
	Rows               int
}

var classOrder = []string{Added, Removed, Moved, Verdict, Fields}

type mdGroup struct {
	class, reason string
	pr            int
	amb           bool
	rows          []Change
}

// WriteMarkdown writes the report for people.
// An empty report is the one line "no truth change". No git, no I/O.
func WriteMarkdown(w io.Writer, r Report) error {
	return WriteMarkdownBudget(w, r, 0, "")
}

// WriteMarkdownBudget is WriteMarkdown with a size budget: when the report is
// longer than maxBytes (0: no budget), the per-row lists of the groups are
// dropped, the largest group first, until it fits. A trimmed group keeps its
// heading and its per-language counts, and says how many rows were left out
// and where: where is the text after "full report: ". The header, the summary
// table and the group headings are never dropped.
func WriteMarkdownBudget(w io.Writer, r Report, maxBytes int, where string) error {
	if len(r.Changes) == 0 && len(r.NewFields) == 0 {
		_, err := io.WriteString(w, "no truth change\n")
		return err
	}
	if maxBytes > 0 && where == "" {
		where = fmt.Sprintf("`harness truth-diff -old %s -new %s -format md`", r.Old, r.New)
	}
	kinds := append([]string(nil), r.Kinds...)
	if len(kinds) == 0 {
		kinds = Kinds()
	}
	known := map[string]bool{}
	for _, k := range kinds {
		known[k] = true
	}
	byKind := map[string][]Change{}
	unknown := 0
	var extra []string
	for _, c := range r.Changes {
		sk := SummaryKind(c)
		if !known[sk] {
			known[sk] = true
			extra = append(extra, sk)
		}
		byKind[sk] = append(byKind[sk], c)
		if c.Reason == "unknown" {
			unknown++
		}
	}
	sort.Strings(extra)
	kinds = append(kinds, extra...)
	shown := kinds[:0:0]
	for _, k := range kinds {
		if kd, ok := registered(k); ok && kd.Optional && len(byKind[k]) == 0 && r.Digests[k] == "" {
			continue // a kind with no rows and no changes: no row in the summary
		}
		shown = append(shown, k)
	}
	kinds = shown

	var b strings.Builder
	fmt.Fprintf(&b, "# Truth changes: %s -> %s\n", r.Old, r.New)
	b.WriteString(toolchainLine(r))
	total := map[string]int{}
	cells := map[string][]string{}
	for _, k := range kinds {
		n := map[string]int{}
		reasons := map[string]bool{}
		for _, c := range byKind[k] {
			n[c.Class]++
			total[c.Class]++
			if c.Reason != "" {
				reasons[c.Reason] = true
			}
		}
		var rs []string
		for x := range reasons {
			rs = append(rs, x)
		}
		sort.Strings(rs)
		cells[k] = []string{fmt.Sprint(n[Added]), fmt.Sprint(n[Removed]), fmt.Sprint(n[Moved]), fmt.Sprint(n[Verdict]), fmt.Sprint(n[Fields]), strings.Join(rs, ", ")}
	}
	fmt.Fprintf(&b, "Totals: +%d rows, -%d, moved %d, verdict changed %d, fields changed %d\n",
		total[Added], total[Removed], total[Moved], total[Verdict], total[Fields])
	fmt.Fprintf(&b, "Unknown reasons: %d rows\n", unknown)
	for _, nf := range r.NewFields {
		fmt.Fprintf(&b, "New field `%s` on %d %s rows, value `%s` (not counted as changes)\n", nf.Field, nf.Rows, nf.Kind, nf.Value)
	}
	b.WriteString("\nRows added only: a baseline can be extended. Rows removed or verdicts changed: the baseline needs a look. Moved rows only need their positions re-keyed. A coverage cell newly filled (not_built or todo to template) counts as added: nothing measured before changed.\n")
	b.WriteString("\n| kind | added | removed | moved | verdict | fields | reason | digest of new |\n|---|--:|--:|--:|--:|--:|---|---|\n")
	for _, k := range kinds {
		c := cells[k]
		d := r.Digests[k]
		if len(d) > 12 {
			d = d[:12]
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s |\n", k, c[0], c[1], c[2], c[3], c[4], c[5], d)
	}

	type section struct {
		kind string
		g    *mdGroup
	}
	var secs []section
	for _, k := range kinds {
		own := map[string][]Change{} // the detail sections keep the rows' own kind
		var names []string
		for _, c := range byKind[k] {
			if own[c.Kind] == nil {
				names = append(names, c.Kind)
			}
			own[c.Kind] = append(own[c.Kind], c)
		}
		sort.Strings(names)
		for _, n := range names {
			for _, g := range mdGroups(own[n]) {
				secs = append(secs, section{n, g})
			}
		}
	}
	full := make([]string, len(secs))
	short := make([]string, len(secs))
	size := b.Len()
	for i, sc := range secs {
		var f, t strings.Builder
		writeMDGroup(&f, sc.kind, sc.g, "")
		full[i] = f.String()
		size += len(full[i])
		if maxBytes > 0 {
			writeMDGroup(&t, sc.kind, sc.g, where)
			short[i] = t.String()
		}
	}
	trim := make([]bool, len(secs))
	if maxBytes > 0 && size > maxBytes {
		order := make([]int, len(secs))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, c int) bool {
			return len(full[order[a]])-len(short[order[a]]) > len(full[order[c]])-len(short[order[c]])
		})
		for _, i := range order {
			if size <= maxBytes || len(short[i]) >= len(full[i]) {
				break
			}
			trim[i] = true
			size += len(short[i]) - len(full[i])
		}
	}
	for i := range secs {
		if trim[i] {
			b.WriteString(short[i])
		} else {
			b.WriteString(full[i])
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func mdGroups(cs []Change) []*mdGroup {
	type gk struct {
		class, reason string
		pr            int
		amb           bool
	}
	m := map[gk]*mdGroup{}
	var gs []*mdGroup
	for _, c := range cs {
		k := gk{c.Class, c.Reason, c.PR, c.Ambiguous}
		g := m[k]
		if g == nil {
			g = &mdGroup{class: c.Class, reason: c.Reason, pr: c.PR, amb: c.Ambiguous}
			m[k] = g
			gs = append(gs, g)
		}
		g.rows = append(g.rows, c)
	}
	rank := func(class string) int {
		for i, c := range classOrder {
			if c == class {
				return i
			}
		}
		return len(classOrder)
	}
	sort.Slice(gs, func(i, j int) bool {
		a, b := gs[i], gs[j]
		switch {
		case a.class != b.class:
			return rank(a.class) < rank(b.class)
		case a.reason != b.reason:
			return a.reason < b.reason
		case a.pr != b.pr:
			return a.pr < b.pr
		}
		return !a.amb && b.amb
	})
	for _, g := range gs {
		sort.Slice(g.rows, func(i, j int) bool {
			a, b := g.rows[i], g.rows[j]
			if a.Lang != b.Lang {
				return a.Lang < b.Lang
			}
			if a.Fixture != b.Fixture {
				return a.Fixture < b.Fixture
			}
			return a.Key < b.Key
		})
	}
	return gs
}

// writeMDGroup writes a group; with where set, it writes the trimmed form.
func writeMDGroup(b *strings.Builder, kind string, g *mdGroup, where string) {
	reason := g.reason
	if reason == "" {
		reason = "no reason"
	}
	if g.reason == Unknown {
		if list := unknownPRs(g.rows); list != "" {
			reason += " (" + list + ")"
		}
	} else if g.pr > 0 {
		reason += fmt.Sprintf(", #%d", g.pr)
	}
	fmt.Fprintf(b, "\n## %s (%d %s, %s)", kind, len(g.rows), g.class, reason)
	if g.amb {
		b.WriteString(" **AMBIGUOUS**: paired by shape and rank, the pairing is a guess")
	}
	b.WriteString("\n\n")
	b.WriteString(langSummary(g.rows))
	b.WriteString(ctxSummary(g.rows))
	if where != "" {
		fmt.Fprintf(b, "\n%d rows left out to keep the release body short. Full report: %s\n", len(g.rows), where)
		return
	}
	b.WriteString("\n```\n")
	shown := g.rows
	if len(shown) > maxShown {
		shown = shown[:maxShown]
	}
	for _, c := range shown {
		fmt.Fprintf(b, "%s\n", rowLine(c))
	}
	b.WriteString("```\n")
	if rest := g.rows[len(shown):]; len(rest) > 0 {
		// The rest is counted per fixture, so a group of 888 rows stays short.
		fmt.Fprintf(b, "\n<details><summary>%d more rows</summary>\n\n```\n", len(rest))
		var order []string
		n := map[string]int{}
		for _, c := range rest {
			name := strings.TrimSpace(c.Lang + " " + c.Fixture)
			if n[name] == 0 {
				order = append(order, name)
			}
			n[name]++
		}
		for _, name := range order {
			fmt.Fprintf(b, "%s: %d\n", name, n[name])
		}
		b.WriteString("```\n\n</details>\n")
	}
}

func rowLine(c Change) string {
	s := strings.TrimSpace(c.Lang+" "+c.Fixture) + " " + c.Key
	if c.Kind == "coverage" { // the key of a coverage row is <lang>-<fixture>: it already says both
		s = c.Key
	}
	var names []string
	for f := range c.Old {
		names = append(names, f)
	}
	for f := range c.New {
		if _, ok := c.Old[f]; !ok {
			names = append(names, f)
		}
	}
	sort.Strings(names)
	for _, f := range names {
		s += fmt.Sprintf("  %s: %v -> %v", f, c.Old[f], c.New[f])
	}
	return s
}

// toolchainLine is "Toolchains: unchanged (...)" when both sides match,
// the changed languages otherwise, and the new side alone with no old one.
func toolchainLine(r Report) string {
	var langs []string
	seen := map[string]bool{}
	add := func(l string) {
		if !seen[l] {
			seen[l] = true
			langs = append(langs, l)
		}
	}
	for l := range r.OldToolchains {
		add(l)
	}
	for l := range r.NewToolchains {
		add(l)
	}
	for l := range r.Toolchains {
		add(l)
	}
	rank := func(l string) int { // go, dart, rust
		for i, x := range []string{"go", "dart", "rust"} {
			if l == x {
				return i
			}
		}
		return 3
	}
	sort.Slice(langs, func(i, j int) bool {
		if rank(langs[i]) != rank(langs[j]) {
			return rank(langs[i]) < rank(langs[j])
		}
		return langs[i] < langs[j]
	})
	if len(langs) == 0 {
		return ""
	}
	if len(r.OldToolchains) == 0 && len(r.NewToolchains) == 0 {
		for i, l := range langs {
			langs[i] = l + " " + r.Toolchains[l]
		}
		return "Toolchains: " + strings.Join(langs, ", ") + "\n"
	}
	var same, diff []string
	for _, l := range langs {
		o, oOK := r.OldToolchains[l]
		n, nOK := r.NewToolchains[l]
		if o == n && oOK == nOK {
			same = append(same, n.Toolchain)
		} else {
			diff = append(diff, fmt.Sprintf("%s %s -> %s", l, o.describe(oOK), n.describe(nOK)))
		}
	}
	if len(diff) == 0 {
		return "Toolchains: unchanged (" + strings.Join(same, ", ") + ")\n"
	}
	return "Toolchains changed: " + strings.Join(diff, "; ") + "\n"
}

// describe is "go1.27.4 (go1.27)", or "(none)" for a side without a _meta.json.
func (i ToolchainInfo) describe(present bool) string {
	if !present {
		return "(none)"
	}
	return fmt.Sprintf("%s (%s)", i.Toolchain, i.LangVersion)
}

// langSummary is "dart: 116 rows in 48 fixtures, go: ..." for the rows of a group.
func langSummary(rows []Change) string {
	n := map[string]int{}
	fx := map[string]map[string]bool{}
	var langs []string
	for _, c := range rows {
		if fx[c.Lang] == nil {
			fx[c.Lang] = map[string]bool{}
			langs = append(langs, c.Lang)
		}
		n[c.Lang]++
		fx[c.Lang][c.Fixture] = true
	}
	sort.Strings(langs)
	var parts []string
	for _, l := range langs {
		name := l
		if name == "" {
			name = "all"
		}
		parts = append(parts, fmt.Sprintf("%s: %d rows in %d fixtures", name, n[l], len(fx[l])))
	}
	return strings.Join(parts, ", ") + "\n"
}

// unknownPRs lists the PRs (number and title) that touched the files of the rows.
func unknownPRs(rows []Change) string {
	seen := map[PRRef]bool{}
	var prs []PRRef
	for _, c := range rows {
		for _, p := range c.PRs {
			if !seen[p] {
				seen[p] = true
				prs = append(prs, p)
			}
		}
	}
	sort.Slice(prs, func(i, j int) bool {
		if prs[i].Number != prs[j].Number {
			return prs[i].Number > prs[j].Number
		}
		return prs[i].Title < prs[j].Title
	})
	var out []string
	for _, p := range prs {
		if p.Number > 0 {
			out = append(out, fmt.Sprintf("#%d %s", p.Number, p.Title))
		} else {
			out = append(out, p.Title)
		}
	}
	return strings.Join(out, "; ")
}
