package table

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// kindFile is the file name of a kind: Rust kinds are Reference ids (chapter/path.Production),
// and a slash cannot be in a file name, so it is written "__" (no kind has "__").
func kindFile(kind string) string { return strings.ReplaceAll(kind, "/", "__") + ".json" }

// kindFileRe is what a <Kind>.json file name looks like: a letter, then letters, digits, "_",
// ".", "-", " " (trap names: lowercase words joined by "-", or "fmt String") and the "__" that stands for "/".
var kindFileRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_. -]*)\.json$`)

// kindLikeRe is a regular file name that looks like a kind file and is not one (a name that kindFileRe does not
// match, but ends in ".json" in any case or in a typo of it): that is an error, because the rows in it
// would be ignored silently. Names that do not end like this (README.md, ".DS_Store", ".claude") stay ignored.
var kindLikeRe = regexp.MustCompile(`(?i)\.(?:json\w*|js|jsn|jso|jsno|josn|jason|jsonl)$`)

// kindFiles lists the kinds of the <Kind>.json regular files of a directory (sorted by name).
// It reads only those: a subdirectory, a name that does not match (".claude", ".DS_Store",
// README.md) is not read and is not an error. A regular file that looks like a kind file and is
// misnamed (Foo.jsn, a bad name before ".json") is an error: its rows would be dropped silently.
// A kind file that is missing is caught by the closed-set checks (check-grammar: every listed kind has its rows).
func kindFiles(dir string) (kinds []string, err error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range ents {
		m := kindFileRe.FindStringSubmatch(e.Name())
		if !e.Type().IsRegular() {
			continue
		}
		if m == nil {
			if !strings.HasPrefix(e.Name(), ".") && kindLikeRe.MatchString(e.Name()) {
				return nil, fmt.Errorf("%s: %q looks like a kind file but its name is not <Kind>.json (a letter, then letters, digits, _ . - and space)", dir, e.Name())
			}
			continue
		}
		kinds = append(kinds, strings.ReplaceAll(m[1], "__", "/"))
	}
	return kinds, nil
}

// kindOf is the kind of a Kind#Variant row id.
func kindOf(id string) string { k, _, _ := strings.Cut(id, "#"); return k }

// LoadDir reads templates/<lang>/rows: one <Kind>.json per syntax kind, each file an array
// of the rows of that kind. The rows come back sorted by kind, then variant, whatever the
// order inside the files.
func LoadDir(dir string) ([]Row, error) {
	kinds, err := kindFiles(dir)
	if err != nil {
		return nil, err
	}
	var all []Row
	owner := map[string]string{}
	for _, k := range kinds {
		path := filepath.Join(dir, kindFile(k))
		rows, err := Load(path)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			if f, dup := owner[r.Kind]; dup && f != path {
				return nil, fmt.Errorf("%s: kind %s is also in %s", path, r.Kind, f)
			}
			if r.Kind != k {
				return nil, fmt.Errorf("%s: row %s has kind %q, the file name says %q", path, r.ID(), r.Kind, k)
			}
			owner[r.Kind] = path
		}
		all = append(all, rows...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Kind != all[j].Kind {
			return all[i].Kind < all[j].Kind
		}
		return all[i].Variant < all[j].Variant
	})
	return all, nil
}

// LoadMeaningDir reads templates/<lang>/meaning: one <Kind>.json per syntax kind. Every
// entry (every row of a class entry) must belong to the file's kind. The entries come back
// sorted by row. A missing directory is an empty table.
func LoadMeaningDir(dir string) ([]Meaning, error) {
	kinds, err := kindFiles(dir)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var all []Meaning
	owner := map[string]string{}
	seen := map[string]string{}
	for _, k := range kinds {
		path := filepath.Join(dir, kindFile(k))
		ms, err := LoadMeaning(path)
		if err != nil {
			return nil, err
		}
		for _, m := range ms {
			kind := kindOf(m.Row)
			if f, dup := owner[kind]; dup && f != path {
				return nil, fmt.Errorf("%s: kind %s is also in %s", path, kind, f)
			}
			if kind != k {
				return nil, fmt.Errorf("%s: row %s has kind %q, the file name says %q", path, m.Row, kind, k)
			}
			if f, dup := seen[m.Row]; dup {
				return nil, fmt.Errorf("%s: row %s is also in %s", path, m.Row, f)
			}
			owner[kind], seen[m.Row] = path, path
		}
		all = append(all, ms...)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Row < all[j].Row })
	return all, nil
}

// CheckFlowReasons checks the rows of one language against its meaning entries: a row has a
// meaning entry (value-flow truth) or, if it is generated (template or nondeterministic; n/a
// and todo rows are exempt), a flow_reason, never both. A no-value or same-path row also has a
// reason text (how the value moves or why none does). It returns every problem, sorted.
func CheckFlowReasons(rows []Row, ms []Meaning) []string {
	has := map[string]bool{}
	for _, m := range ms {
		has[m.Row] = true
	}
	var errs []string
	seen := map[string]bool{}
	for _, r := range rows {
		id := r.ID()
		seen[id] = true
		switch {
		case has[id] && (r.FlowReason != "" || r.State == "n/a"):
			errs = append(errs, id+": has a meaning entry and no flow truth reason is allowed")
		case !has[id] && r.Generated() && r.FlowReason == "":
			errs = append(errs, id+": no meaning entry and no flow_reason")
		case (r.FlowReason == "no-value" || r.FlowReason == "same-path") && r.Reason == "":
			errs = append(errs, id+": flow_reason "+r.FlowReason+" without a reason text")
		}
	}
	for _, m := range ms {
		if !seen[m.Row] {
			errs = append(errs, m.Row+": meaning entry of a row that is not in the table")
		}
	}
	sort.Strings(errs)
	return errs
}

// CheckFlowSameAs checks flow_same_as (docs/SPEC.md §4): it is only on a row whose flow_reason is
// same-path, and each id it names is a row of the language that has a meaning entry. Those are
// errors, and so is a same-path row without flow_same_as. The errors are returned sorted.
func CheckFlowSameAs(rows []Row, ms []Meaning) (errs []string) {
	has := map[string]bool{}
	for _, m := range ms {
		has[m.Row] = true
	}
	exists := map[string]bool{}
	for _, r := range rows {
		exists[r.ID()] = true
	}
	for _, r := range rows {
		id := r.ID()
		if r.FlowReason != "same-path" {
			if len(r.FlowSameAs) > 0 {
				errs = append(errs, id+": flow_same_as on a row whose flow_reason is not same-path")
			}
			continue
		}
		if len(r.FlowSameAs) == 0 {
			errs = append(errs, id+": same-path row without flow_same_as")
		}
		dup := map[string]bool{}
		for _, o := range r.FlowSameAs {
			if dup[o] {
				errs = append(errs, id+": flow_same_as names "+o+" more than once")
			}
			dup[o] = true
			switch {
			case !exists[o]:
				errs = append(errs, id+": flow_same_as names "+o+", which is not a row of this language")
			case !has[o]:
				errs = append(errs, id+": flow_same_as names "+o+", which has no meaning entry")
			}
		}
	}
	sort.Strings(errs)
	return errs
}
