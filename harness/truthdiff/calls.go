package truthdiff

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func init() {
	Register(Kind{
		Name:           "calls",
		Read:           readCalls,
		Pair:           pairCalls,
		PositionFields: []string{"site", "callee", "stmt"},
	})
}

// callFields are the compared fields of a calls row; calls rows have no verdict.
var callFields = []string{"kind", "via", "via_entry", "via_syntax", "order", "modes", "derived", "ctx", "prog"} // ctx: combo rows only

// Pos is a source position "file:line:col".
type Pos struct {
	File      string
	Line, Col int
}

// ParsePos parses "file:line:col".
func ParsePos(s string) (Pos, error) {
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return Pos{}, fmt.Errorf("bad position %q", s)
	}
	j := strings.LastIndex(s[:i], ":")
	if j < 0 {
		return Pos{}, fmt.Errorf("bad position %q", s)
	}
	line, err1 := strconv.Atoi(s[j+1 : i])
	col, err2 := strconv.Atoi(s[i+1:])
	if err1 != nil || err2 != nil {
		return Pos{}, fmt.Errorf("bad position %q", s)
	}
	return Pos{s[:j], line, col}, nil
}

func (p Pos) String() string { return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col) }

func (p Pos) less(q Pos) bool {
	if p.Line != q.Line {
		return p.Line < q.Line
	}
	return p.Col < q.Col
}

// ParseCallee splits a callee id "file:line:col name" into its position and
// name; the name is the part after the first space.
func ParseCallee(s string) (Pos, string, error) {
	posText, name, ok := strings.Cut(s, " ")
	if !ok {
		return Pos{}, "", fmt.Errorf("bad callee %q", s)
	}
	p, err := ParsePos(posText)
	return p, name, err
}

func readCalls(t Tree) ([]Row, error) { return readCallsAt(t, "calls", "truth/", 3, "") }

// readCallsAt reads <prefix><lang>/[truth/]<fixture>.calls.jsonl: depth is the number of path parts.
func readCallsAt(t Tree, kind, prefix string, depth int, dir string) ([]Row, error) {
	files, err := t.Files(prefix)
	if err != nil {
		return nil, err
	}
	var rows []Row
	seen := map[string]bool{}
	for _, f := range files {
		parts := strings.Split(f.Path, "/")
		if len(parts) != depth || !strings.HasSuffix(parts[depth-1], ".calls.jsonl") {
			continue
		}
		if !pathWanted(parts, dir) {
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
				fixture = strings.TrimSuffix(parts[depth-1], ".calls.jsonl")
			}
			site, _ := m["site"].(string)
			callee, _ := m["callee"].(string)
			stmt, hasStmt := m["stmt"].(string)
			if _, _, err := ParseCallee(callee); err != nil {
				return nil, fmt.Errorf("%s: %v", f.Path, err)
			}
			if _, err := ParsePos(site); err != nil {
				return nil, fmt.Errorf("%s: %v", f.Path, err)
			}
			_, name, _ := ParseCallee(callee)
			key := fmt.Sprintf("%s/%s/%s/%s/%v/%s", lang, fixture, site, callee, m["implicit"], stmt)
			if sc, _ := m["scenario"].(string); sc != "" && kind == "prog-calls" {
				key += "/" + sc // a program's scenarios call the same sites
			}
			if kind == "combo-xmod-calls" || kind == "combo-async-calls" || kind == "combo-dyn-calls" || kind == "combo-nest-calls" || kind == "combo-try-calls" { // a fixture has several contexts (xmod and xwork; the async ones, two directions), whose calls inside lib/ can be at the same sites
				ctx, _ := m["ctx"].(string)
				key += "/" + ctx
				if m["dir"] == "ret" { // the return direction of an async fixture calls the same sites (G18)
					key += "/ret"
				}
			}
			if dir != "" {
				key = lang + "/" + dir + "/" + key[len(lang)+1:]
			}
			if seen[key] {
				return nil, fmt.Errorf("%s: duplicate calls key %s", f.Path, key)
			}
			seen[key] = true
			shape := fmt.Sprintf("%s/%s/%s/%v/%v/%v/%v/%v/%v", lang, fixture, name, m["implicit"],
				m["kind"], m["via"], m["via_entry"], m["via_syntax"], hasStmt)
			if sc, _ := m["scenario"].(string); sc != "" && kind == "prog-calls" {
				shape += "/" + sc
			}
			// A combo row's context and direction are part of its identity, not of
			// its position: rows of another context inserted into a fixture must not
			// change the count of this context's shape (a func-lit callee has the
			// same name in every context).
			if strings.HasPrefix(kind, "combo-") {
				ctx, _ := m["ctx"].(string)
				shape += "/ctx=" + ctx
				if m["dir"] == "ret" {
					shape += "/ret"
				}
			}
			fields := map[string]any{"site": site, "callee": callee}
			if hasStmt {
				fields["stmt"] = stmt
			}
			for _, n := range callFields {
				if v, ok := m[n]; ok {
					fields[n] = v
				}
			}
			ctx, _ := m["ctx"].(string)
			rows = append(rows, Row{Kind: kind, Lang: lang, Fixture: fixture, Key: key, Shape: shape, Fields: fields, Ctx: ctx})
		}
	}
	return rows, nil
}

// compareCalls compares the compared fields only; the positions are not.
func compareCalls(o, n Row) (Change, bool) {
	pick := func(r Row) Row {
		f := map[string]any{}
		for _, name := range callFields {
			if v, ok := r.Fields[name]; ok {
				f[name] = v
			}
		}
		r.Fields = f
		return r
	}
	return Compare(Kind{}, pick(o), pick(n))
}

func sortByPos(rows []Row) {
	pos := func(r Row) (Pos, Pos) {
		s, _ := ParsePos(r.Fields["site"].(string))
		c, _, _ := ParseCallee(r.Fields["callee"].(string))
		return s, c
	}
	sort.SliceStable(rows, func(i, j int) bool {
		si, ci := pos(rows[i])
		sj, cj := pos(rows[j])
		if si != sj {
			return si.less(sj)
		}
		return ci.less(cj)
	})
}

// pairCalls pairs by exact key, then by rank within equal-count shapes
// (section 1.3). Unequal counts are ambiguous.
func pairCalls(k Kind, old, new []Row) []Change {
	var out []Change
	oldBy := map[string]Row{}
	for _, r := range old {
		oldBy[r.Key] = r
	}
	newKeys := map[string]bool{}
	for _, n := range new {
		newKeys[n.Key] = true
	}
	var restOld, restNew []Row
	for _, n := range new {
		o, ok := oldBy[n.Key]
		if !ok {
			restNew = append(restNew, n)
		} else if c, ok := compareCalls(o, n); ok {
			c.Key = n.Key
			out = append(out, c)
		}
	}
	for _, o := range old {
		if !newKeys[o.Key] {
			restOld = append(restOld, o)
		}
	}
	oldShape, newShape := map[string][]Row{}, map[string][]Row{}
	var shapes []string
	for _, r := range restOld {
		if _, ok := oldShape[r.Shape]; !ok && len(newShape[r.Shape]) == 0 {
			shapes = append(shapes, r.Shape)
		}
		oldShape[r.Shape] = append(oldShape[r.Shape], r)
	}
	for _, r := range restNew {
		if _, ok := newShape[r.Shape]; !ok && len(oldShape[r.Shape]) == 0 {
			shapes = append(shapes, r.Shape)
		}
		newShape[r.Shape] = append(newShape[r.Shape], r)
	}
	for _, s := range shapes {
		os, ns := oldShape[s], newShape[s]
		if len(os) == len(ns) {
			sortByPos(os)
			sortByPos(ns)
			for i := range ns {
				c, changed := compareCalls(os[i], ns[i])
				if !changed {
					c = Change{Kind: ns[i].Kind, Lang: ns[i].Lang, Fixture: ns[i].Fixture, Old: map[string]any{}, New: map[string]any{}}
					c.Class = Moved
				}
				c.Key = ns[i].Key
				// A pair that moved and also changed a field is class fields; the
				// position fields that differ are in Old and New next to the others.
				for _, f := range k.PositionFields {
					if ov, nv := os[i].Fields[f], ns[i].Fields[f]; !sameJSON(ov, nv) {
						c.Old[f], c.New[f] = ov, nv
					}
				}
				c.Lang, c.Fixture = ns[i].Lang, ns[i].Fixture
				out = append(out, c)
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
