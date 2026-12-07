// Package combos is the core of G13 (docs/G13-PLAN.md): the representative rule of §1.2, combos/<lang>/reps.json, the
// nine contexts and the loader of the context templates. It is not imported by harness/truth (the Rust shared input
// hash covers that package's imports).
package combos

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// Rep is the representatives of one base row: E the first explicit int flow, I the first implicit one (either may be
// empty), C the control. The ids are those of the row's flow truth.
type Rep struct {
	E string `json:"E,omitempty"`
	I string `json:"I,omitempty"`
	C string `json:"C"`
}

// Context is one context of docs/G13-PLAN.md §2.2: NA is its reason when it does not apply to the language.
type Context struct{ Name, NA string }

var contextNames = []string{"call", "generic", "file", "pkg", "closure", "iface", "field", "elem", "ref"}

// Contexts lists the contexts of a language in the order of the plan; Dart's `ref` has its n/a reason.
func Contexts(lang string) []Context {
	var cs []Context
	for _, n := range contextNames {
		c := Context{Name: n}
		if lang == "dart" && n == "ref" {
			c.NA = "n/a: Dart has no pointer or reference argument: a callee cannot write into a caller's variable; an object field is the `field` context"
		}
		cs = append(cs, c)
	}
	return cs
}

// truthRow is the part of a flow truth row the rule reads.
type truthRow struct {
	ID       string `json:"id"`
	Flow     bool   `json:"flow"`
	Implicit bool   `json:"implicit"`
	Type     string `json:"type"`
}

func readTruth(path string) (map[string]truthRow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rows := map[string]truthRow{}
	for _, l := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		var r truthRow
		if err := json.Unmarshal(l, &r); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		rows[r.ID] = r
	}
	return rows, nil
}

// Reps applies the rule of §1.2 to every row that has a positive int flow. It returns the representatives by fixture id.
func Reps(lang, root string) (map[string]Rep, error) {
	ms, err := table.LoadMeaningDir(filepath.Join(root, "templates", lang, "meaning"))
	if err != nil {
		return nil, err
	}
	out := map[string]Rep{}
	for _, m := range ms {
		kind, variant, _ := strings.Cut(m.Row, "#")
		if variant == "" {
			variant = "-"
		}
		id := gen.ID(table.Row{Kind: kind, Variant: variant})
		tr, err := readTruth(filepath.Join(root, "truth", lang, id+".flow.jsonl"))
		if os.IsNotExist(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		var rep Rep
		for _, f := range m.Flows {
			t := tr[f.ID]
			if table.FlowType(f) != table.TypeInt || !t.Flow {
				continue
			}
			if f.Implicit && rep.I == "" {
				rep.I = f.ID
			} else if !f.Implicit && rep.E == "" {
				rep.E = f.ID
			}
		}
		if rep.E == "" && rep.I == "" {
			continue
		}
		if c, ok := tr[table.CtrlID]; !ok || c.Type != table.TypeInt {
			return nil, fmt.Errorf("%s: row %s has no int control %s", lang, m.Row, table.CtrlID)
		}
		rep.C = table.CtrlID
		out[id] = rep
	}
	return out, nil
}

// Path is the file of the representatives of a language.
func Path(root, lang string) string { return filepath.Join(root, "combos", lang, "reps.json") }

// Read reads the recorded representatives; a missing file is empty.
func Read(root, lang string) (map[string]Rep, error) {
	data, err := os.ReadFile(Path(root, lang))
	if os.IsNotExist(err) {
		return map[string]Rep{}, nil
	} else if err != nil {
		return nil, err
	}
	m := map[string]Rep{}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("%s: %w", Path(root, lang), err)
	}
	return m, nil
}

// Merge keeps every recorded entry as it is and applies the rule only to the rows without one (§1.2, 4). An entry whose row
// exists but has no positive int flow any more is an error (the same one as Check's); an entry whose row is gone is dropped.
func Merge(root, lang string, recorded, computed map[string]Rep) (map[string]Rep, error) {
	out := map[string]Rep{}
	for id, r := range computed {
		out[id] = r
	}
	var errs []string
	for id, r := range recorded {
		if _, ok := computed[id]; ok {
			out[id] = r
		} else if _, err := readTruth(filepath.Join(root, "truth", lang, id+".flow.jsonl")); err == nil {
			errs = append(errs, noFlowMsg(lang, id))
		} // else: an entry is removed only with its row
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return nil, errors.New(strings.Join(errs, "\n"))
	}
	return out, nil
}

func noFlowMsg(lang, id string) string {
	return fmt.Sprintf("%s: entry %s: the row has no positive int flow any more", Path("", lang), id)
}

// Marshal writes reps.json deterministically (keys sorted, one entry per line).
func Marshal(reps map[string]Rep) []byte {
	ids := make([]string, 0, len(reps))
	for id := range reps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b bytes.Buffer
	b.WriteString("{\n")
	for i, id := range ids {
		k, _ := json.Marshal(id)
		v, _ := json.Marshal(reps[id])
		fmt.Fprintf(&b, "  %s: %s", k, v)
		if i < len(ids)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("}\n")
	return b.Bytes()
}

// Write records the representatives of a language: the rule for rows without an entry, the recorded entries as they are.
func Write(root, lang string) error {
	computed, err := Reps(lang, root)
	if err != nil {
		return err
	}
	rec, err := Read(root, lang)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(Path(root, lang)), 0o755); err != nil {
		return err
	}
	merged, err := Merge(root, lang, rec, computed)
	if err != nil {
		return err
	}
	return os.WriteFile(Path(root, lang), Marshal(merged), 0o644)
}

// Check enforces §1.2: every row with a positive int flow has an entry, every entry's ids exist in the base truth with the
// type and implicitness of the table, and no entry outlives its row. It returns the problems.
func Check(root, lang string) []string {
	computed, err := Reps(lang, root)
	if err != nil {
		return []string{err.Error()}
	}
	rec, err := Read(root, lang)
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	for id := range computed {
		if _, ok := rec[id]; !ok {
			errs = append(errs, fmt.Sprintf("%s: row %s has flow truth but no entry (run harness gen-combos -lang %s)", Path("", lang), id, lang))
		}
	}
	for id, r := range rec {
		tr, err := readTruth(filepath.Join(root, "truth", lang, id+".flow.jsonl"))
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: entry %s has no row: %v", Path("", lang), id, err))
			continue
		}
		if _, ok := computed[id]; !ok {
			errs = append(errs, noFlowMsg(lang, id))
		}
		for _, p := range []struct {
			name, fid string
			implicit  bool
		}{{"E", r.E, false}, {"I", r.I, true}} {
			if p.fid == "" {
				continue
			}
			if t, ok := tr[p.fid]; !ok || t.Type != table.TypeInt || t.Implicit != p.implicit || !t.Flow {
				errs = append(errs, fmt.Sprintf("%s: entry %s.%s = %q is not an int flow of the base truth with implicit=%v", Path("", lang), id, p.name, p.fid, p.implicit))
			}
		}
		if c, ok := tr[r.C]; !ok || c.Type != table.TypeInt || r.C == "" {
			errs = append(errs, fmt.Sprintf("%s: entry %s.C = %q is not an int control of the base truth", Path("", lang), id, r.C))
		}
		if r.E == "" && r.I == "" {
			errs = append(errs, fmt.Sprintf("%s: entry %s has neither E nor I", Path("", lang), id))
		}
	}
	sort.Strings(errs)
	return errs
}

// readReasons reads templates/<lang>/combos/<name>.json ({"<fixture>" or "<fixture>@<ctx>" or "<ctx>": reason}); a missing file is empty,
// any other read or parse error is returned.
func readReasons(root, lang, name string) (map[string]string, error) {
	m := map[string]string{}
	path := filepath.Join(root, "templates", lang, "combos", name+".json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	} else if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}
