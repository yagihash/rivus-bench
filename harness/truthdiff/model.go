package truthdiff

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// Warning is a kind that could not be read from a tree; it is not an error.
type Warning struct {
	Kind string `json:"kind"`
	Msg  string `json:"msg"`
}

// WarnError is returned by a Read for a tree it cannot read: DiffW turns it
// into a Warning and no rows, and the other kinds are unaffected.
type WarnError struct{ Err error }

func (e *WarnError) Error() string { return e.Err.Error() }
func (e *WarnError) Unwrap() error { return e.Err }

// Change classes.
const (
	Added   = "added"
	Removed = "removed"
	Moved   = "moved"
	Verdict = "verdict"
	Fields  = "fields"
)

// Row is one row of one kind of truth.
type Row struct {
	Kind    string
	Lang    string
	Fixture string
	Key     string // exact identity at one ref
	Shape   string // position-free identity (kinds that pair by shape)
	Rank    int
	Fields  map[string]any // values; numbers are json.Number
	Ctx     string         // the context of a combo row
}

// Change is one difference between two trees.
type Change struct {
	Kind      string         `json:"kind"`
	Class     string         `json:"class"`
	Lang      string         `json:"lang,omitempty"`
	Fixture   string         `json:"fixture,omitempty"`
	Key       string         `json:"key"`
	Old       map[string]any `json:"old,omitempty"` // the differing fields only
	New       map[string]any `json:"new,omitempty"`
	Reason    string         `json:"reason,omitempty"`
	PR        int            `json:"pr,omitempty"`
	PRs       []PRRef        `json:"prs,omitempty"` // every PR that touched the file, newest first
	Ambiguous bool           `json:"ambiguous,omitempty"`
	Shape     string         `json:"-"` // the shape of an ambiguous group (calls, cfg)
	Ctx       string         `json:"-"` // the context of a combo row
}

// PRRef is a pull request (number 0: a squash commit with no number) and its title.
type PRRef struct {
	Number int    `json:"number,omitempty"`
	Title  string `json:"title"`
}

// Kind is one kind of truth.
type Kind struct {
	Name           string
	Read           func(Tree) ([]Row, error)
	Pair           func(k Kind, old, new []Row) []Change
	PositionFields []string // a difference only here is "moved"
	VerdictFields  []string // a difference here is "verdict"
	Optional       bool     // left out of the summary and the digests while it has no rows and no changes
}

var kinds = map[string]Kind{}

// Register adds a kind; call it from an init() of the kind's file.
func Register(k Kind) {
	if _, dup := kinds[k.Name]; dup {
		panic("truthdiff: kind registered twice: " + k.Name)
	}
	if k.Pair == nil {
		k.Pair = PairByKey
	}
	kinds[k.Name] = k
}

// rowKinds maps the Kind of a row or change to the registered kind it
// belongs to, where they differ. The detail sections keep the row's own kind.
var rowKinds = map[string]string{"bodiless": "lists", "meta": "lists", "perf-meta": "perf", "perf-flow": "perf"}

// SummaryKind is the registered kind a change is counted under in the summary.
func SummaryKind(c Change) string {
	if k, ok := rowKinds[c.Kind]; ok {
		return k
	}
	return c.Kind
}

func registered(name string) (Kind, bool) { k, ok := kinds[name]; return k, ok }

// Kinds returns the registered kind names, sorted.
func Kinds() []string {
	var s []string
	for n := range kinds {
		s = append(s, n)
	}
	sort.Strings(s)
	return s
}

// PairByKey pairs rows with equal exact keys and classifies the differences.
func PairByKey(k Kind, old, new []Row) []Change {
	oldBy := map[string]Row{}
	for _, r := range old {
		oldBy[r.Key] = r
	}
	var out []Change
	seen := map[string]bool{}
	for _, n := range new {
		seen[n.Key] = true
		o, ok := oldBy[n.Key]
		if !ok {
			out = append(out, Change{Kind: n.Kind, Class: Added, Lang: n.Lang, Fixture: n.Fixture, Key: n.Key})
			continue
		}
		if c, ok := Compare(k, o, n); ok {
			out = append(out, c)
		}
	}
	for _, o := range old {
		if !seen[o.Key] {
			out = append(out, Change{Kind: o.Kind, Class: Removed, Lang: o.Lang, Fixture: o.Fixture, Key: o.Key})
		}
	}
	return out
}

// Compare classifies the difference of two paired rows; false when equal.
func Compare(k Kind, o, n Row) (Change, bool) {
	isPos, isVerdict := set(k.PositionFields), set(k.VerdictFields)
	c := Change{Kind: n.Kind, Lang: n.Lang, Fixture: n.Fixture, Key: n.Key, Old: map[string]any{}, New: map[string]any{}}
	var pos, verdict, other bool
	names := map[string]bool{}
	for f := range o.Fields {
		names[f] = true
	}
	for f := range n.Fields {
		names[f] = true
	}
	for f := range names {
		ov, ok1 := o.Fields[f]
		nv, ok2 := n.Fields[f]
		if ok1 == ok2 && sameJSON(ov, nv) {
			continue
		}
		c.Old[f], c.New[f] = ov, nv
		switch {
		case isPos[f]:
			pos = true
		case isVerdict[f]:
			verdict = true
		default:
			other = true
		}
	}
	switch {
	case verdict && filledCell(n.Kind, c.Old["state"], c.New["state"]):
		c.Class = Added // a cell newly filled: nothing measured before changed
	case verdict:
		c.Class = Verdict
	case other:
		c.Class = Fields
	case pos:
		c.Class = Moved
	default:
		return c, false
	}
	return c, true
}

// filledCell reports a coverage cell that went from not_built or todo to
// template: it is counted as added, not as a verdict change.
func filledCell(kind string, from, to any) bool {
	return kind == "coverage" && (from == "not_built" || from == "todo") && to == "template"
}

// sameJSON compares two values by their JSON encodings, so 1 and "1", or
// null and a number, differ.
func sameJSON(a, b any) bool {
	x, err1 := json.Marshal(a)
	y, err2 := json.Marshal(b)
	if err1 != nil || err2 != nil {
		return fmt.Sprintf("%#v", a) == fmt.Sprintf("%#v", b)
	}
	return bytes.Equal(x, y)
}

func set(s []string) map[string]bool {
	m := map[string]bool{}
	for _, v := range s {
		m[v] = true
	}
	return m
}

// Diff compares the given kinds (all registered kinds when empty) of two trees.
// The changes are sorted by kind, lang, fixture, key.
func Diff(old, new Tree, names []string) ([]Change, error) {
	out, _, err := DiffW(old, new, names)
	return out, err
}

// DiffW is Diff with the warnings of the kinds a tree could not be read for.
func DiffW(old, new Tree, names []string) ([]Change, []Warning, error) {
	var warns []Warning
	warned := map[string]bool{}
	read := func(k Kind, t Tree, side string) ([]Row, error) {
		rows, err := k.Read(t)
		var w *WarnError
		if errors.As(err, &w) {
			warns = append(warns, Warning{k.Name, side + ": " + w.Error()})
			warned[k.Name] = true
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s (%s): %w", k.Name, side, err)
		}
		return rows, nil
	}
	if len(names) == 0 {
		names = Kinds()
	}
	var out []Change
	ctxs := map[string]string{}
	for _, name := range names {
		k, ok := kinds[name]
		if !ok {
			return nil, nil, fmt.Errorf("unknown kind %q", name)
		}
		o, err := read(k, old, "old")
		if err != nil {
			return nil, nil, err
		}
		n, err := read(k, new, "new")
		if err != nil {
			return nil, nil, err
		}
		if warned[name] {
			continue // one side has no rows: a pairing would list every row
		}
		for _, r := range append(append([]Row(nil), o...), n...) {
			if r.Ctx != "" {
				ctxs[r.Kind+"\x00"+r.Key] = r.Ctx
			}
		}
		out = append(out, k.Pair(k, o, n)...)
	}
	fillCtx(out, ctxs)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Lang != b.Lang {
			return a.Lang < b.Lang
		}
		if a.Fixture != b.Fixture {
			return a.Fixture < b.Fixture
		}
		return a.Key < b.Key
	})
	return out, warns, nil
}
