// Package combos is the core of G13: the representative rule of §1.2, combos/<lang>/reps.json, the
// nine contexts and the loader of the context templates. It is not imported by harness/truth (the Rust shared input
// hash covers that package's imports).
package combos

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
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

// Context is one context: NA is its reason when it does not apply to the language.
type Context struct{ Name, NA string }

// The names of the contexts, in the order of the plan. xmod and xwork (G17) are the contexts of the callee in another module with its own
// manifest: xmod joins the two by the manifest (replace, path dependency, workspace), xwork (Go only) by a committed go.work. Their
// fixtures are the tree combos/<lang>/xmod, not combos/<lang>/fixtures: see IsXmod.
var contextNames = []string{"call", "generic", "file", "pkg", "closure", "iface", "field", "elem", "ref", "xmod", "xwork", "xmod-deep", "xmod-method",
	"await", "then", "listen", "listen-async", "awaitfor", "go", "chan", "wg", "thread", "mpsc", "scope",
	"reflect-call", "reflect-method", "reflect-index", "dynamic-call", "dynamic-fn", "fn-apply", "any-downcast", "any-method",
	"bound", "impl-arg", "impl-ret", "bound-dyn", "mixin"}

// staticOwn are the static dispatch contexts (G23), own to Rust: a trait bound (`fn f<T: Trait>(x: &T)`), `&impl Trait` as an argument,
// `-> impl Trait` as a result, and `bound-dyn`, the control of the first: the same call with a `&dyn Trait`, which is a `dispatch` and not a
// `static-dispatch`. Go and Dart have no such context, so they get no cell for them (not even n/a): Contexts leaves them out.
var staticOwn = []string{"bound", "impl-arg", "impl-ret", "bound-dyn"}

// mixinNA is the reason Go and Rust have no `mixin` context (G23): a cause of the language. Dart's `class C with M` is its own.
const mixinNA = "n/a: the language has no mixin: Go has no class and Rust has no class to mix a mixin into (a trait with default methods is the `iface` context, and its impl is explicit)"

// IsStatic tells whether the context is one of the static dispatch contexts of Rust (G23).
func IsStatic(ctx string) bool { return slices.Contains(staticOwn, ctx) }

// The async contexts (G18): the body of the construct runs inside an async or concurrent callee, with one writer and one reader that
// blocks on the writer's completion. Each language has its own (asyncOwn); the others are n/a with a reason of the language. Their
// fixtures are the tree combos/<lang>/async, not combos/<lang>/fixtures: see IsAsync.
var asyncOwn = map[string][]string{
	"dart": {"await", "then", "listen", "listen-async", "awaitfor"}, "go": {"go", "chan", "wg"}, "rust": {"thread", "mpsc", "scope"},
}

// asyncNA is the reason a language has no async context of another's: a cause of the language.
var asyncNA = map[string]string{
	"dart": "n/a: Dart has no goroutine, channel or WaitGroup (its concurrency is isolates, which G18 excludes) and no OS thread, mpsc channel or scoped thread",
	"go":   "n/a: Go has no async/await, Future, Stream or `await for` (its concurrency is goroutines and channels), and no OS thread, mpsc channel or scoped thread",
	"rust": "n/a: Rust async needs a third-party runtime (tokio), which G18 excludes, so it has no await, Future, Stream or `await for`; its threads and channels are `thread`, `mpsc` and `scope`, not goroutines, `chan` or WaitGroup",
}

// The dyn contexts (G22): the callee is reached by a dynamic call (Go `reflect`, Dart `dynamic` and `Function.apply`, Rust `dyn Any`). Each
// language has its own (dynOwn); the others are n/a with a reason of the language. Their fixtures are the tree combos/<lang>/dyn: see IsDyn.
var dynOwn = map[string][]string{
	"go": {"reflect-call", "reflect-method", "reflect-index"}, "dart": {"dynamic-call", "dynamic-fn", "fn-apply"}, "rust": {"any-downcast", "any-method"},
}

// dynNA is the reason a language has no dyn context of another's: a cause of the language.
var dynNA = map[string]string{
	"go":   "n/a: Go has no `dynamic` type or Function.apply and no `dyn Any` downcast (its dynamic calls are `reflect.Value.Call`)",
	"dart": "n/a: Dart has no `reflect` package at run time (dart:mirrors is out of scope) and no `dyn Any` downcast (its dynamic calls are `dynamic` receivers and Function.apply)",
	"rust": "n/a: Rust has no runtime reflection, `dynamic` type or Function.apply (std::any only tests and recovers a type: it cannot look up a function or method by name)",
}

// Tree names of the two-direction trees under combos/<lang>: the async one (G18) and the dyn one (G22).
const (
	TreeAsync = "async"
	TreeDyn   = "dyn"
	TreeNest  = "nest"
	TreeTry   = "try"
)

// The try contexts (TRY-a): the body, with its one sink call, sits inside exception handling. Each language has its own forms (tryOwn):
// Go's `defer` with `recover`, Dart's `try`/`catch`/`finally`, Rust's `?` and `std::panic::catch_unwind`. Rust has no `finally` (its
// cell is n/a in templates/rust/combos/try/na.json). Their fixtures are a pick of the representatives (templates/<lang>/combos/try/fixtures.json,
// the argument direction only), in the tree combos/<lang>/try.
var tryOwn = map[string][]string{
	"go":   {"try-rethrow", "try-swallow", "try-return", "try-finally"},
	"dart": {"try-rethrow", "try-swallow", "try-return", "try-finally"},
	"rust": {"try-rethrow", "try-rethrow-q", "try-swallow", "try-return", "try-finally"},
}

// TryContexts are the try contexts of a language (TRY-a); the contexts of combos/<lang>/try/_meta.json.
func TryContexts(lang string) []string { return tryOwn[lang] }

// NestPairs are the contexts of the nest tree (G23): the ordered pairs <outer>+<inner> of sync contexts. Group A: every ordered pair of
// distinct contexts among call, generic, iface and closure (12). Group B: field and ref stacked with closure and iface, in both orders (8).
// Group C: closure, iface and generic with themselves (3). xmod, async and dyn contexts are not nested.
func NestPairs() []string {
	var ps []string
	a := []string{"call", "generic", "iface", "closure"}
	for _, o := range a {
		for _, i := range a {
			if o != i {
				ps = append(ps, o+"+"+i)
			}
		}
	}
	for _, f := range []string{"field", "ref"} {
		for _, c := range []string{"closure", "iface"} {
			ps = append(ps, f+"+"+c, c+"+"+f)
		}
	}
	return append(ps, "closure+closure", "iface+iface", "generic+generic")
}

// IsDyn tells whether the context is one of the G22 contexts, which have a tree of their own (combos/<lang>/dyn).
func IsDyn(ctx string) bool {
	for _, cs := range dynOwn {
		if slices.Contains(cs, ctx) {
			return true
		}
	}
	return false
}

// DynContexts are the dyn contexts of a language (G22); the contexts of combos/<lang>/dyn/_meta.json.
func DynContexts(lang string) []string { return dynOwn[lang] }

// TreeContexts are the contexts of a language in the two-direction tree (TreeAsync, TreeDyn or TreeNest).
func TreeContexts(tree, lang string) []string {
	if tree == TreeNest {
		return NestContexts(lang)
	}
	if tree == TreeDyn {
		return dynOwn[lang]
	}
	if tree == TreeTry {
		return tryOwn[lang]
	}
	return asyncOwn[lang]
}

// IsAsync tells whether the context is one of the G18 contexts, which have a tree of their own (combos/<lang>/async).
func IsAsync(ctx string) bool {
	for _, cs := range asyncOwn {
		if slices.Contains(cs, ctx) {
			return true
		}
	}
	return false
}

// AsyncContexts are the async contexts of a language (G18), in the order of the plan; the contexts of combos/<lang>/async/_meta.json.
func AsyncContexts(lang string) []string { return asyncOwn[lang] }

// IsXmod tells whether the context is one of the G17 contexts, which have a tree of their own (combos/<lang>/xmod).
func IsXmod(ctx string) bool {
	return ctx == "xmod" || ctx == "xwork" || IsXmodPicked(ctx)
}

// xmodPickedOwn are the contexts of the xmod tree that only a pick of the fixtures has (ER-X, templates/<lang>/combos/xmod/fixtures.json: the E
// representative of each listed fixture and its control, no I): `xmod-deep`, whose callee in the other module passes the argument on to a second
// function of that module, which holds the body, and `xmod-method`, whose callee is a method of a type of that module. A language joins with the
// task that writes its templates; until then it has no cell for them.
var xmodPickedOwn = map[string][]string{"go": {"xmod-deep", "xmod-method"}, "dart": {"xmod-deep", "xmod-method"}, "rust": {"xmod-deep", "xmod-method"}}

// IsXmodPicked tells whether the context is one of the xmod contexts of a pick of fixtures (xmodPickedOwn).
func IsXmodPicked(ctx string) bool { return ctx == "xmod-deep" || ctx == "xmod-method" }

// XmodPickedContexts are the xmod contexts of a language that only the picked fixtures have; XmodFixtures reads the pick.
func XmodPickedContexts(lang string) []string { return xmodPickedOwn[lang] }

// XmodFixtures reads templates/<lang>/combos/xmod/fixtures.json: the fixtures that have the picked xmod contexts, each with the shape it stands for.
// It is nil, with no error, for a language with no such context.
func XmodFixtures(root, lang string) (map[string]string, error) {
	if len(xmodPickedOwn[lang]) == 0 {
		return nil, nil
	}
	if _, err := os.Stat(filepath.Join(root, "templates", lang, "combos", "xmod", "fixtures.json")); os.IsNotExist(err) {
		return nil, nil
	}
	return PickedFixtures(root, lang, "xmod")
}

// BaseContexts are the contexts of the G13 and G14 matrices: Contexts without the xmod, async and dyn ones, which have trees of their own.
func BaseContexts(lang string) []Context {
	var cs []Context
	for _, c := range Contexts(lang) {
		if !IsXmod(c.Name) && !IsAsync(c.Name) && !IsDyn(c.Name) {
			cs = append(cs, c)
		}
	}
	return cs
}

// Contexts lists the contexts of a language in the order of the plan; Dart's `ref` has its n/a reason.
func Contexts(lang string) []Context {
	var cs []Context
	for _, n := range contextNames {
		if IsStatic(n) && lang != "rust" {
			continue
		}
		c := Context{Name: n}
		if lang == "dart" && n == "ref" {
			c.NA = "n/a: Dart has no pointer or reference argument: a callee cannot write into a caller's variable; an object field is the `field` context"
		}
		if n == "mixin" && lang != "dart" {
			c.NA = mixinNA
		}
		if IsAsync(n) && !slices.Contains(asyncOwn[lang], n) {
			c.NA = asyncNA[lang]
		}
		if IsDyn(n) && !slices.Contains(dynOwn[lang], n) {
			c.NA = dynNA[lang]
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
func Reps(lang, root string) (map[string]Rep, error) { return RepsOf(lang, root, table.TypeInt) }

// ctrlOf is the id of the control of value type typ: ctrl-1 for int (as always), and for string the entry's control of that
// type (ctrl-1 when its first flow is a string, else ctrl-2). It is "" when the entry has none.
func ctrlOf(m table.Meaning, typ string) string {
	if typ == table.TypeInt {
		return table.CtrlID
	}
	for _, c := range table.Controls(m) {
		if c.Value == typ {
			return c.ID
		}
	}
	return ""
}

// RepsOf is Reps for the flows of the value type typ (int or string): the same rule, the control of that type. A row with no
// positive flow of the type has no entry. A string entry uses the row's own string control (ctrl-1 or ctrl-2), never the int one:
// the combo of a type needs a control that holds that type.
func RepsOf(lang, root, typ string) (map[string]Rep, error) {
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
			if table.FlowType(f) != typ || !t.Flow {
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
		ctrl := ctrlOf(m, typ)
		if c, ok := tr[ctrl]; !ok || ctrl == "" || c.Type != typ {
			return nil, fmt.Errorf("%s: row %s has no %s control %s", lang, m.Row, typ, ctrl)
		}
		rep.C = ctrl
		out[id] = rep
	}
	return out, nil
}

// Path is the file of the representatives of a language.
func Path(root, lang string) string { return PathOf(root, lang, table.TypeInt) }

// PathOf is the file of the representatives of a type: reps.json for int, reps-<type>.json for the others. A string entry
// has the id of the same base row as the int one; the types are told apart by the flow ids and the truth rows' `type`.
func PathOf(root, lang, typ string) string {
	if typ == table.TypeInt {
		return filepath.Join(root, "combos", lang, "reps.json")
	}
	return filepath.Join(root, "combos", lang, "reps-"+typ+".json")
}

// Read reads the recorded representatives; a missing file is empty.
func Read(root, lang string) (map[string]Rep, error) { return ReadOf(root, lang, table.TypeInt) }

// ReadOf is Read for a type.
func ReadOf(root, lang, typ string) (map[string]Rep, error) {
	data, err := os.ReadFile(PathOf(root, lang, typ))
	if os.IsNotExist(err) {
		return map[string]Rep{}, nil
	} else if err != nil {
		return nil, err
	}
	m := map[string]Rep{}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("%s: %w", PathOf(root, lang, typ), err)
	}
	return m, nil
}

// Merge keeps every recorded entry as it is and applies the rule only to the rows without one (§1.2, 4). An entry whose row
// exists but has no positive int flow any more is an error (the same one as Check's); an entry whose row is gone is dropped.
func Merge(root, lang string, recorded, computed map[string]Rep) (map[string]Rep, error) {
	return MergeOf(root, lang, table.TypeInt, recorded, computed)
}

// MergeOf is Merge for a type.
func MergeOf(root, lang, typ string, recorded, computed map[string]Rep) (map[string]Rep, error) {
	out := map[string]Rep{}
	for id, r := range computed {
		out[id] = r
	}
	var errs []string
	for id, r := range recorded {
		if _, ok := computed[id]; ok {
			out[id] = r
		} else if _, err := readTruth(filepath.Join(root, "truth", lang, id+".flow.jsonl")); err == nil {
			errs = append(errs, noFlowMsg(lang, id, typ))
		} else if !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err.Error()) // a truth file that cannot be read or parsed is not a row that is gone
		} // else: an entry is removed only with its row
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return nil, errors.New(strings.Join(errs, "\n"))
	}
	return out, nil
}

// typeFlag is the gen-combos flag that selects the file of typ: none for int, the default.
func typeFlag(typ string) string {
	if typ == table.TypeInt {
		return ""
	}
	return " -type " + typ
}

func noFlowMsg(lang, id, typ string) string {
	return fmt.Sprintf("%s: entry %s: the row has no positive %s flow any more", PathOf("", lang, typ), id, typ)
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
func Write(root, lang string) error { return WriteOf(root, lang, table.TypeInt) }

// WriteOf is Write for a type.
func WriteOf(root, lang, typ string) error {
	computed, err := RepsOf(lang, root, typ)
	if err != nil {
		return err
	}
	rec, err := ReadOf(root, lang, typ)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(PathOf(root, lang, typ)), 0o755); err != nil {
		return err
	}
	merged, err := MergeOf(root, lang, typ, rec, computed)
	if err != nil {
		return err
	}
	return os.WriteFile(PathOf(root, lang, typ), Marshal(merged), 0o644)
}

// Check enforces §1.2: every row with a positive int flow has an entry, every entry's ids exist in the base truth with the
// type and implicitness of the table, and no entry outlives its row. It returns the problems.
func Check(root, lang string) []string { return CheckOf(root, lang, table.TypeInt) }

// CheckOf is Check for a type.
func CheckOf(root, lang, typ string) []string {
	computed, err := RepsOf(lang, root, typ)
	if err != nil {
		return []string{err.Error()}
	}
	rec, err := ReadOf(root, lang, typ)
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	for id := range computed {
		if _, ok := rec[id]; !ok {
			errs = append(errs, fmt.Sprintf("%s: row %s has flow truth but no entry (run harness gen-combos -lang %s%s)", PathOf("", lang, typ), id, lang, typeFlag(typ)))
		}
	}
	for id, r := range rec {
		tr, err := readTruth(filepath.Join(root, "truth", lang, id+".flow.jsonl"))
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: entry %s has no row: %v", PathOf("", lang, typ), id, err))
			continue
		}
		if _, ok := computed[id]; !ok {
			errs = append(errs, noFlowMsg(lang, id, typ))
		}
		for _, p := range []struct {
			name, fid string
			implicit  bool
		}{{"E", r.E, false}, {"I", r.I, true}} {
			if p.fid == "" {
				continue
			}
			if t, ok := tr[p.fid]; !ok || t.Type != typ || t.Implicit != p.implicit || !t.Flow {
				errs = append(errs, fmt.Sprintf("%s: entry %s.%s = %q is not %s flow of the base truth with implicit=%v", PathOf("", lang, typ), id, p.name, p.fid, article(typ), p.implicit))
			}
		}
		if c, ok := tr[r.C]; !ok || c.Type != typ || r.C == "" {
			errs = append(errs, fmt.Sprintf("%s: entry %s.C = %q is not %s control of the base truth", PathOf("", lang, typ), id, r.C, article(typ)))
		}
		if r.E == "" && r.I == "" {
			errs = append(errs, fmt.Sprintf("%s: entry %s has neither E nor I", PathOf("", lang, typ), id))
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

// article puts "a" or "an" before a type name in a message.
func article(typ string) string {
	if typ == table.TypeInt {
		return "an " + typ
	}
	return "a " + typ
}

// NestContexts are the nest contexts of a language: NestPairs. A pair a language cannot build (the pairs of `ref` for Dart) is an n/a cell
// of templates/<lang>/combos/nest/na.json, so that the coverage shows it.
func NestContexts(lang string) []string { return NestPairs() }

// NestFixtures reads templates/<lang>/combos/nest/fixtures.json: the fixtures of the nest tree, each with the syntax family it stands for.
// A nest fixture is one E representative of reps.json (its control with it, and no I): nest does not widen the representatives.
func NestFixtures(root, lang string) (map[string]string, error) {
	return PickedFixtures(root, lang, TreeNest)
}

// TryFixtures reads templates/<lang>/combos/try/fixtures.json: the fixtures of the try tree (TRY-a), each with the call shape it stands for.
func TryFixtures(root, lang string) (map[string]string, error) {
	return PickedFixtures(root, lang, TreeTry)
}

// PickedFixtures reads templates/<lang>/combos/<tree>/fixtures.json (the nest and try trees): one E representative of reps.json per entry.
func PickedFixtures(root, lang, tree string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(root, "templates", lang, "combos", tree, "fixtures.json"))
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("templates/%s/combos/%s/fixtures.json: %w", lang, tree, err)
	}
	reps, err := Read(root, lang)
	if err != nil {
		return nil, err
	}
	seen := map[string]string{}
	for id, fam := range m {
		if reps[id].E == "" {
			return nil, fmt.Errorf("templates/%s/combos/%s/fixtures.json: %s has no E representative in reps.json", lang, tree, id)
		}
		if prev, ok := seen[fam]; ok {
			return nil, fmt.Errorf("templates/%s/combos/%s/fixtures.json: %s and %s are both of the family %q", lang, tree, prev, id, fam)
		}
		seen[fam] = id
	}
	return m, nil
}
