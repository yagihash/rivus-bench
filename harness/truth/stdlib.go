package truth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
)

// The stdlib set (docs/SPEC.md §10): stdlib/<lang>/<kind>/ is one fixture per kind, made by gen-stdlib from templates/<lang>/stdlib/<kind>.json,
// and its truth is stdlib/<lang>/truth/<kind>.flow.jsonl (one row per entry, that is per operand of a std function). There is no calls truth:
// a call into std is not a row (docs/SPEC.md §3) and no probe sees it, and the fixture functions the variants call have no probes either.
// The `collections` kind has no take of its own: its rows are tables like the other kinds, and CI takes the kinds in 2 shards per language (scripts/ci/lib.sh stdlib_mode).
// The take is the one of combos: the fixture is built once, its variants run with the four FlowSources (the string lane of §4.3, every
// decision sequence), and the calls the probes saw are only checked (below). What is new is `carry`, which the run decides.
//
// carry. Over the four source strings (FlowSources as "src-1", "src6", "src-37", "src1000") the take counts the distinct sink values of the
// variant: 1 is `none` (the result is the same for every source); 2 or 3 is `part` (a piece of the source: some sources collapse); 4 is
// `whole` for a string sink and `derived` for an int sink (a length, an index; a bool is sunk as 0/1). The entry's `carry` is a claim: when the
// run says another, the take fails, in either direction, and neither is accepted silently (fix the template's constants or the claim). The
// row's `verbatim` is observed too: every string the sink received contains the source string of its pass. A `none` row has flow false and
// reason no-dependence. The control of each entry (ctrl_1_<id>) is checked as a control, but has no row: one row per variant is the contract.
//
// value_dependent (the probe pass). A `none` row says the four sources give one result, but the source strings are all alike ("src6"), so a
// parse or a test of the text (int.tryParse(s) ?? 0, s.isEmpty) hides its dependence on the value. After the carry decision the take runs the
// same fixture once more with the probe strings of rt.ProbeStrings (digits, a negative number, true, false, an empty string, a JSON object, a
// base64, a hex and a URL-escaped string; source value rt.ProbeBase+i makes the runtimes' source_string return probe i; the lists of the
// three runtimes are the same, which a test checks), and counts the distinct sink values over the probes. A `none` row with 2 or more is
// marked value_dependent: true; the others omit the field. The pass only marks: flow, carry and reason are the ones decided above. The pass
// is run twice and the take fails when the marks differ.
//
// The HTML pass. The four sources and the probe strings hold no character that HTML escapes, so an escaping call and a plain one give the same
// sinks. An entry with `html_pass: true` (carry whole, a string sink; read by table.StdHTMLPass) is also run with one source string that has them,
// rt.HTMLStrings[0] (source value rt.HTMLBase), twice, and its row gets `html_verbatim` (every sink string holds that source as it was) and,
// when the call neutralised it, the mark `neutralised: ["xss"]` when the call neutralised it (htmlVerdictOf: the value is still there and none of `<`, `>`, `"`, `'` or a bare `&` is left).
// The pass changes no other field of the row, and a row without `html_pass` has none of these fields.
//
// The take runs the Go, the Dart and the Rust driver (the string lane, the carry decision and verbatim are shared; Dart's stdlib/dart/pubspec.yaml is
// not read by the take: dartBuildIn writes the package configuration; Rust builds each kind's crate stdlib/rust/<kind> (its package is named <kind>) in the layout of a fixture,
// as the other sets do). An entry lists the implicit-call kinds of its call (`implicit_calls`, `std-callback` for a closure that std runs); an implicit call that a run observes and no listed kind claims fails.

// StdlibMeta is the name of the record of the toolchain of the set, in stdlib/<lang>.
const StdlibMeta = "_meta.json"

// StdlibLang is the language l for the fixtures of stdlib/<lang>.
func StdlibLang(l Lang) (Lang, error) {
	if l.FlowCalls == nil || (l.Name != "go" && l.Name != "dart" && l.Name != "rust") {
		return l, fmt.Errorf("the stdlib set is for -lang go, dart and rust only")
	}
	in := filepath.Join("stdlib", l.Name)
	l.Build = func(root, id, tmp string, wrapped []byte) (string, error) {
		switch l.Name {
		case "dart":
			return dartBuildIn(in, root, id, tmp, wrapped, nil)
		case "rust":
			return rustBuildIn(in, root, id, tmp, wrapped, nil)
		}
		return goBuildIn(in, root, id, tmp, wrapped)
	}
	return l, nil
}

// StdlibDir is stdlib/<lang>/truth, where the truth of the set is.
func StdlibDir(root, lang string) string { return filepath.Join(root, "stdlib", lang, "truth") }

// WriteStdlib writes the files of TakeStdlib to stdlib/<lang>/truth, and, when all is true (a take of every kind), the record of the toolchain.
func WriteStdlib(root string, l Lang, files map[string][]byte, all bool) error {
	if err := writeDir(StdlibDir(root, l.Name), files); err != nil || !all {
		return err
	}
	b, err := l.Meta(root)
	if err != nil {
		return err
	}
	var m map[string]any
	if err = json.Unmarshal(b, &m); err != nil {
		return err
	}
	meta := map[string]any{"flow_sources": FlowSources, "schema": 1}
	for _, k := range []string{"lang", "lang_version", "toolchain"} {
		meta[k] = m[k]
	}
	if b, err = Canon(meta); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "stdlib", l.Name, StdlibMeta), b, 0o644)
}

// TakeStdlib takes the truth of the kinds of stdlib/<l.Name> that have a table (only the ones opt.Only selects; the files of the other
// kinds are kept as committed): <kind>.flow.jsonl. l is the result of StdlibLang.
func TakeStdlib(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	var kinds []string
	for _, k := range table.StdKinds {
		if _, err := os.Stat(filepath.Join(root, "templates", l.Name, "stdlib", k+".json")); err == nil {
			kinds = append(kinds, k)
		}
	}
	if len(kinds) == 0 {
		return nil, fmt.Errorf("no table in templates/%s/stdlib", l.Name)
	}
	sel := make([]bool, len(kinds))
	for i := range sel {
		sel[i] = true
	}
	var err error
	if len(opt.Only) > 0 {
		if sel, err = selectIDs(kinds, opt.Only); err != nil {
			return nil, err
		}
	}
	tmp := ""
	if opt.Builds != nil {
		tmp = opt.Builds.dir
	} else {
		if tmp, err = os.MkdirTemp("", "take-stdlib-"); err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmp)
	}
	files, errs := map[string][]byte{}, make([]error, len(kinds))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i, kind := range kinds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var flow []byte
			var err error
			if sel[i] {
				flow, err = takeStdKind(root, l, kind, tmp, opt.Builds)
			}
			mu.Lock()
			defer mu.Unlock()
			if !sel[i] {
				errs[i] = keepCommittedIn(StdlibDir(root, l.Name), kind, files)
			} else {
				files[kind+".flow.jsonl"], errs[i] = flow, err
			}
			if opt.Stats != nil {
				if sel[i] {
					opt.Stats.Taken++
				} else {
					opt.Stats.Left++
				}
			}
		}()
	}
	wg.Wait()
	var msgs []string
	for _, e := range errs {
		if e != nil {
			msgs = append(msgs, e.Error())
		}
	}
	if len(msgs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}
	return files, nil
}

// stdCarry is the carry the run decides: the number of distinct sink values over the four sources, and the type of the sink.
func stdCarry(distinct int, sink string) string {
	switch {
	case distinct <= 1:
		return "none"
	case distinct < len(FlowSources):
		return "part"
	case sink == table.TypeInt:
		return "derived"
	}
	return "whole"
}

// distinctSinks is the number of different sink values over the sources: the value of one source is the set of the traces of its runs.
func distinctSinks[T int | string](perSource [][][]T) int {
	seen := map[string]bool{}
	for _, traces := range perSource {
		set := map[string]bool{}
		for _, t := range traces {
			b, _ := json.Marshal(t)
			set[string(b)] = true
		}
		var keys []string
		for k := range set {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		seen[strings.Join(keys, ";")] = true
	}
	return len(seen)
}

// verbatim reports whether every string the sink received, in every run, holds the source string of its pass.
func verbatim(perSource [][][]string) bool {
	any := false
	for i, traces := range perSource {
		for _, t := range traces {
			for _, s := range t {
				if any = true; !strings.Contains(s, "src"+strconv.Itoa(FlowSources[i])) {
					return false
				}
			}
		}
	}
	return any
}

func takeStdKind(root string, l Lang, kind, tmp string, builds *Builds) (flow []byte, err error) {
	id := "stdlib-" + kind
	fail := func(format string, a ...any) ([]byte, error) {
		return nil, fmt.Errorf("%s %s: %s", id, l.Name, fmt.Sprintf(format, a...))
	}
	ms, err := table.LoadStdlib(filepath.Join(root, "templates", l.Name, "stdlib", kind+".json"), kind)
	if err != nil {
		return nil, err
	}
	if errs := table.CheckStdlib(kind, ms); len(errs) > 0 {
		return fail("%s", strings.Join(errs, "\n"))
	}
	implicit, err := table.StdImplicitCalls(filepath.Join(root, "templates", l.Name, "stdlib", kind+".json"), ms)
	if err != nil {
		return nil, err
	}
	src, err := os.ReadFile(filepath.Join(root, "stdlib", l.Name, kind, l.File))
	if err != nil {
		return nil, fmt.Errorf("%s: %w (gen-stdlib writes it)", id, err)
	}
	wrapped, back, err := l.Wrap(src)
	if err != nil {
		return fail("wrap: %v", err)
	}
	art, err := builds.build(id, func() (string, error) { return l.Build(root, kind, tmp, wrapped) })
	if err != nil {
		return fail("%v", err)
	}
	obs, strs, log, err := l.FlowCalls(art, FlowSources)
	if err != nil {
		return fail("%v", err)
	}
	marks, err := probeMarks(l, art, ms)
	if err != nil {
		return fail("%v", err)
	}
	html, err := htmlPass(l, art, filepath.Join(root, "templates", l.Name, "stdlib", kind+".json"), ms)
	if err != nil {
		return fail("%v", err)
	}
	lines := strings.Split(string(src), "\n")
	var rows []string
	for _, m := range ms {
		f := m.Flows[0]
		fn, sinkT := table.FuncName(f.ID), table.SinkType(f)
		per, ok := obs[fn]
		if !ok || len(per) != len(FlowSources) {
			return fail("%s: %s was not run with %d source values", m.Row, fn, len(FlowSources))
		}
		n, vb, called := 0, false, sinkCalled(per)
		if sinkT == table.TypeString {
			sp := strs[fn]
			if sp == nil {
				sp = make([][][]string, len(FlowSources))
			}
			n, vb, called = distinctSinks(sp), verbatim(sp), sinkCalled(sp)
		} else {
			n = distinctSinks(per)
		}
		if !called {
			return fail("%s: the sink of %s is never called, so it tests nothing", m.Row, fn)
		}
		got := stdCarry(n, sinkT)
		if got != f.Carry {
			return fail("%s: carry is claimed %s, the runs say %s (%d distinct sink values of %d; fix the constants of the body or the claim)", m.Row, f.Carry, got, n, len(FlowSources))
		}
		// a row without flow is not implicit (docs/SPEC.md §10): a none entry marked implicit is a wrong claim, not something to fix silently
		if got == "none" && f.Implicit {
			return fail("%s: marked implicit, but the runs say none (no flow, so nothing is implicit; drop \"implicit\")", m.Row)
		}
		// the control of the entry: its sink is called and does not change with the source
		ctrl := "ctrl_1_" + strings.TrimPrefix(fn, "flow_")
		for _, c := range table.Controls(m) {
			if c.Name == table.CtrlName {
				if msg := checkFlow(m.Row, ctrl, false, c.Sink, obs, strs); msg != "" {
					return fail("%s", msg)
				}
			}
		}
		// the row's implicit is the entry's claim, as in the base set: a flow decided only by comparing the source (an equality, an order or a
		// predicate test, in the body or inside the std function) is implicit (docs/SPEC.md §10). The run cannot see it, so the table says it.
		row, err := flowRow(kind, l.File, lines, nil, false, fn, table.StdlibID(l.Name, m.Row), table.FlowType(f), sinkT, "", got != "none", f.Implicit)
		if err != nil {
			return fail("%v", err)
		}
		row["std_func"], row["std_pkg"], row["std_kind"], row["carry"], row["verbatim"] = m.Std, m.Pkg, m.Kind, got, vb
		if got == "none" {
			row["reason"] = "no-dependence"
			if marks[fn] {
				row["value_dependent"] = true
			}
		}
		if v, ok := html[fn]; ok {
			row["html_verbatim"] = v.verbatim
			if v.neutralised {
				row["neutralised"] = []string{"xss"}
			}
		}
		line, err := Canon(row)
		if err != nil {
			return fail("%v", err)
		}
		rows = append(rows, string(line))
		cs := log[fn]
		if err = MapBack([]rt.Run{{Calls: cs}}, back); err != nil {
			return fail("%s: %v", fn, err)
		}
		// the calls the probes saw in the runs of the variant are not truth: an implicit call observed here that none of the entry's
		// implicit_calls kinds claims fails (a listed kind that is not observed is allowed)
		es, _ := edgesOf([]rt.Run{{Calls: cs}})
		if _, err = l.Resolve(src, implicit[m.Row], es); err != nil {
			return fail("%s: %v", m.Row, err)
		}
	}
	sort.Strings(rows)
	return []byte(strings.Join(rows, "")), nil
}

// htmlVerdict is what the HTML pass saw of one variant: whether every string the sink received holds the HTML source string as it was, and
// whether the std call neutralised it (docs/SPEC.md §10, the HTML pass).
type htmlVerdict struct{ verbatim, neutralised bool }

// htmlCore is the part of rt.HTMLStrings[0] that is not an HTML character: a sink string that holds it still holds the source.
const htmlCore = "src7"

// htmlVerdictOf judges the strings that the sink of a variant received over the runs of the HTML pass (one source). The value must still be
// there (every string holds htmlCore, or the entry's claim of whole is wrong); then the call neutralised it when no string holds any of the five
// characters of the source as it was: `<`, `>`, `"`, `'` and an `&` that does not begin a character reference. The rule is defined in
// docs/SPEC.md §10 ("The mark neutralised"); it reads the observed strings only, never a function name.
// charRef is a character reference (`&lt;`, `&#34;`, `&#x27;`): an `&` that begins one is an escape, not the character as it was.
var charRef = regexp.MustCompile(`&(#[0-9]+|#[xX][0-9a-fA-F]+|[A-Za-z][A-Za-z0-9]*);`)

// htmlLeft is whether s holds one of `<`, `>`, `"`, `'` or a bare `&`.
func htmlLeft(s string) bool {
	return strings.ContainsAny(charRef.ReplaceAllString(s, ""), `<>"'&`)
}

func htmlVerdictOf(perSource [][][]string) (htmlVerdict, error) {
	var v htmlVerdict
	v.verbatim = true
	n, bad := 0, false
	for _, traces := range perSource {
		for _, t := range traces {
			for _, s := range t {
				n++
				if !strings.Contains(s, htmlCore) {
					return v, fmt.Errorf("the sink received %q, which does not hold %s: the value did not reach it", s, htmlCore)
				}
				v.verbatim = v.verbatim && strings.Contains(s, rt.HTMLStrings[0])
				bad = bad || htmlLeft(s)
			}
		}
	}
	if n == 0 {
		return v, fmt.Errorf("the sink was never called")
	}
	v.neutralised = !v.verbatim && !bad
	return v, nil
}

// htmlPass is the HTML pass (docs/SPEC.md §10): the entries of the table with `html_pass` are run once more with rt.HTMLStrings[0] as the source, and the
// verdict of each, by function name, goes in its row. It runs twice and fails when the two passes differ. A table without such an entry runs nothing.
func htmlPass(l Lang, art, tablePath string, ms []table.Meaning) (map[string]htmlVerdict, error) {
	on, err := table.StdHTMLPass(tablePath, ms)
	if err != nil || len(on) == 0 {
		return nil, err
	}
	var first map[string]htmlVerdict
	for i := 0; i < 2; i++ {
		_, strs, err := l.Flows(art, []int{rt.HTMLBase}, "")
		if err != nil {
			return nil, fmt.Errorf("HTML pass: %w", err)
		}
		got := map[string]htmlVerdict{}
		for _, m := range ms {
			if !on[m.Row] {
				continue
			}
			fn := table.FuncName(m.Flows[0].ID)
			if got[fn], err = htmlVerdictOf(strs[fn]); err != nil {
				return nil, fmt.Errorf("HTML pass: %s: %w", m.Row, err)
			}
		}
		if i == 0 {
			first = got
		} else if fmt.Sprint(first) != fmt.Sprint(got) {
			return nil, fmt.Errorf("the HTML pass is not stable: %v then %v", first, got)
		}
	}
	return first, nil
}

// probeMarks is the probe pass: the functions of the variants of ms (the ones with a none carry) whose sink takes more than one value over
// the probe strings. It runs twice and fails when the two passes differ (a mark has to be stable).
func probeMarks(l Lang, art string, ms []table.Meaning) (map[string]bool, error) {
	if !hasNone(ms) { // no row to mark: the two passes would only be run to be thrown away
		return map[string]bool{}, nil
	}
	return StableMarks(func() (map[string]bool, error) { return probePass(l, art, ms) })
}

// ProbeSources are the source values of the probe pass: rt.ProbeBase+i makes a runtime's source_string return probe string i.
func ProbeSources() []int {
	var srcs []int
	for i := range rt.ProbeStrings {
		srcs = append(srcs, rt.ProbeBase+i)
	}
	return srcs
}

// StableMarks runs a probe pass twice and fails when the marks of the two runs differ. The control rows of the combos and programs sets
// use it as the stdlib set does (docs/SPEC.md §10).
func StableMarks(pass func() (map[string]bool, error)) (map[string]bool, error) {
	var first map[string]bool
	for i := 0; i < 2; i++ {
		got, err := pass()
		if err != nil {
			return nil, err
		}
		if i == 0 {
			first = got
		} else if fmt.Sprint(first) != fmt.Sprint(got) {
			return nil, fmt.Errorf("the probe marks are not stable: %v then %v", first, got)
		}
	}
	return first, nil
}

// sinkMarks reads the marks of the functions fns (name -> whether the sink is a string) from the runs of the probe pass: the sink takes more
// than one value.
func sinkMarks(obs FlowObs, strs FlowStrObs, fns map[string]bool) map[string]bool {
	marks := map[string]bool{}
	for fn, isString := range fns {
		if isString {
			marks[fn] = distinctSinks(strs[fn]) > 1
		} else {
			marks[fn] = distinctSinks(obs[fn]) > 1
		}
	}
	return marks
}

func probePass(l Lang, art string, ms []table.Meaning) (map[string]bool, error) {
	obs, strs, err := l.Flows(art, ProbeSources(), "")
	if err != nil {
		return nil, fmt.Errorf("probe pass: %w", err)
	}
	fns := map[string]bool{}
	for _, m := range ms {
		if isNone(m) {
			f := m.Flows[0]
			fns[table.FuncName(f.ID)] = table.SinkType(f) == table.TypeString
		}
	}
	return sinkMarks(obs, strs, fns), nil
}

// isNone reports whether the first flow of a meaning has the none carry: the one predicate for which meanings are probed.
func isNone(m table.Meaning) bool { return m.Flows[0].Carry == "none" }

// hasNone reports whether a meaning has a flow with the none carry, the only rows the probe pass marks.
func hasNone(ms []table.Meaning) bool {
	for _, m := range ms {
		if isNone(m) {
			return true
		}
	}
	return false
}
