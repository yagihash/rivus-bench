// Package table loads and validates the coverage table (templates/<lang>/rows/<Kind>.json)
// against the syntax kinds the toolchain lists (grammar/<lang>/kinds.txt).
//
// # Principle
//
// Every language gets one small lister that prints the kinds the toolchain knows, one per line, sorted, into
// grammar/<lang>/kinds.txt (committed; how each is made is the doc of grammar/<lang>). The table
// (templates/<lang>/rows/<Kind>.json, one file per kind) has a row for each kind or for each split of a kind.
// A test fails if a listed kind has no row, or a row names a kind that is no longer listed. Only
// <Kind>.json regular files (a kind is a letter, then letters, digits, `_ . -` and spaces) of the rows and
// meaning directories are read (anything else there is ignored); a misnamed rows file shows as a listed kind
// without rows, a misnamed meaning file as a row with neither a meaning entry nor a flow_reason.
//
// Every row has one of four states (docs/SPEC.md §7 for the contract): template (a fixture whose whole truth
// is deterministic), nondeterministic (a fixture and the truth that is deterministic: the language does not
// decide the order of some of its events; it needs a template and a reason that says what is not decided,
// and has no `order`), todo (not written yet) and n/a (not executable, with a reason). Only n/a and todo
// have no fixture.
//
// # Splits
//
// A kind with several meanings is split: `kind` -> `kind#variant`. A kind that is not split has one row with
// variant `-`. The lister output is the source of truth for kind names. Every row has a `split` column with
// one of two values:
//
//   - machine: the variants come from an enumeration the toolchain provides, and the generator makes the rows:
//     Go go/token (the operator of BinaryExpr, UnaryExpr, AssignStmt, IncDecStmt; the keyword of BranchStmt
//     and GenDecl), Dart analyzer's TokenType (the operators of BinaryExpression, PrefixExpression,
//     PostfixExpression, AssignmentExpression), Rust the Reference's alternatives (grammar/rust). A short,
//     reviewable "operator class" table (for example Go &&/|| short-circuit versus the rest) is used only to
//     share a template between operators that behave alike; the rows stay one per operator (grouping rows
//     would blunt what the machine enumeration is for).
//   - hand: the split follows the meaning, which no enumeration gives (Go range by the ranged type, Dart's 3
//     forms of for, CallExpr function / method / closure / ...). The table records the split and the reason,
//     written once.
//
// COVERAGE.md shows the column, so a reader sees which rows a human chose.
//
// # arch
//
// A row whose template is in a `#[cfg(target_arch = "x86_64")]` block (Rust inline assembly, which is
// supported on x86_64 only) carries "arch": "x86_64". The only value is x86_64; it is on template grammar
// rows, and check-grammar checks it both ways (a row with arch has a template with that
// #[cfg(target_arch = "..")], and a template with one belongs to a row with arch). It is not a state: the row
// is template and has a fixture and truth like any other, and a machine that is not x86_64 simply does not
// run it (the fixture compiles there with the block cfg'd out, and take-truth leaves the committed truth of
// the row as it is). COVERAGE.md shows `template (x86_64 only)` in the state cell, and coverage.json has
// `arch` on the row and the counts. The structural n/a parts of inline assembly need no mark.
//
// # Traps (source: trap)
//
// Some pitfalls are not a syntax kind: Rust std macros (println!, vec!, assert!, format!, ...), Go fmt calling
// String(), sort calling Less, errors calling Is/Unwrap, Dart List.sort calling a comparator, Dart's cascade,
// late, await for, and so on. They are rows of the same table, in the same files and with the same fields,
// with source: trap. The row's kind is the trap's name (lowercase words joined by `-`, such as
// null-aware-cascade), its variant is `-`, and the file is named after it. The only fields that grammar rows
// lack are fixtures, fixture_implicit and grep. A trap row shows its trap in one of two ways:
//
//   - its own template (template set, fixtures empty): the fixture is fixtures/<lang>/<kind> like any row's,
//     written by hand with its implicit_calls (Go's fmt-string, fmt-error, fmt-format, fmt-gostring,
//     errors-is, errors-as, errors-unwrap, and the std callbacks sort-sort, sort-slice, sort-search,
//     slices-sortfunc, slices-indexfunc and strings-map are of this kind: tostring or std-callback, the call
//     of the std function being the site and via_entry);
//   - the fixtures of other rows (fixtures set, template empty, state: template): the trap is a syntax some
//     grammar rows' fixtures already contain (Dart's `?..` is in the fixture of CascadeExpression), so nothing
//     is generated for it. `fixtures` lists the fixture ids, and `grep` is a regexp that the code of every one
//     of them has to match (comments are cut off first; the committed fixtures have no wrapper). `go test
//     ./harness/traps` fails when a fixture does not exist or does not match.
//
// The row's implicit_calls are the implicit-call kinds the trap makes (Dart: interpolation -> tostring, late ->
// lazy-init, a call method -> call, await for over an async* generator -> await-for); a trap with none lists
// none. `go test ./harness/traps` also fails when one of them is not an `implicit: true` line of that kind in
// the committed truth/<lang>/<fixture>.calls.jsonl of every fixture the row names that expects it (a row with
// its own template: its own fixture); a fixture that has the trap's syntax but not the call stays listed: the
// optional fixture_implicit (fixture id -> kinds, possibly []) gives that fixture its own expected kinds in
// place of the row's implicit_calls (the grep is kept: it shows that the fixture has the syntax, which the
// truth alone does not). Both checks run for every language that has trap rows. In COVERAGE.md the `implicit`
// column counts implicit_calls, and shows `+ N flow` for a row's flow_implicit_calls; the implicit column of a
// pointer row shows the expected kinds (`-` when none) instead of a count. Trap rows are not counted in the
// grammar coverage (the "every listed kind has a row" check looks only at source: grammar rows); coverage.json
// counts them apart for the badges.
//
// # flow_implicit_calls (optional, any row)
//
// The kinds that only the value-flow bodies of the row make. The base take reads implicit_calls only, both
// ways, and the combos take moves the flow bodies into other functions, where they make calls the template
// part does not: it resolves with implicit_calls plus flow_implicit_calls (Row.ComboKinds). The rule stays
// strict: a listed kind that nothing observed is allowed in a combos fixture (it has no fixture() part), and
// an observed implicit call that no listed kind claims fails. A kind that fixture() itself makes belongs in
// implicit_calls, not here (the base take would fail it as "listed but not observed" otherwise).
//
// # The three kinds of n/a, and the fixed reasons (part.go, lexical.go)
//
// (1) Lexical (Rust only): by the chapter of the production, automatic, the fixed reason of
// grammar/rust/lexical. (2) Structural (every language): the row has "structural": true and one of two fixed
// reasons (below); Go's FieldList and Field are `part of StructType, FuncType, InterfaceType: covered by the
// row of StructType, FuncType, InterfaceType`. (3) Judged: every other n/a, with a free reason a person wrote.
// ValidatePartReasons (for every language) fails when structural is on a row that is not an n/a grammar row or
// whose reason is not one of the two fixed forms, and when an n/a row without structural has a reason worded
// like a structural one (it starts with `alternation` or `part of `). COVERAGE.md and coverage.json count the
// three apart per language: the n/a count is only the judged rows, with lexical (Rust) and structural beside
// it, and a structural row's state reads `n/a: structural: <reason>`.
package table

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Row is one row of the table: a kind, or one split of a kind.
type Row struct {
	Kind    string `json:"kind"`
	Variant string `json:"variant"` // "-" when the kind is not split
	Split   string `json:"split"`   // machine | hand
	Source  string `json:"source"`  // grammar | trap
	State   string `json:"state"`   // template | nondeterministic | todo | n/a
	Reason  string `json:"reason"`
	// Structural marks an n/a grammar row that is a part of other productions or an alternation of
	// them, with a fixed-form reason (part.go); it is counted apart from the n/a rows a person judged.
	Structural    bool     `json:"structural,omitempty"`
	Template      string   `json:"template"`
	ImplicitCalls []string `json:"implicit_calls"`
	// FlowImplicitCalls are the kinds that only the value-flow bodies of the row make (the combos take, G13): the combos take
	// resolves with ImplicitCalls plus these, and a kind that no run observes is allowed. The template part (the base take) never
	// reads them, so a kind that fixture() does not make cannot be put in ImplicitCalls.
	FlowImplicitCalls []string `json:"flow_implicit_calls,omitempty"`
	FreshProcess      bool     `json:"fresh_process"`
	// Arch is set on a row whose template is in a #[cfg(target_arch = "<Arch>")] block (Rust inline
	// assembly, DESIGN.md §2.6): its truth is taken only on that machine, in CI, and the take on
	// another machine leaves the committed truth of the row as it is. Empty is every machine.
	Arch string `json:"arch,omitempty"`
	// Order is "forced" for a template that has goroutines and fixes their order with
	// synchronization it owns (DESIGN.md §2.1); the truth records it.
	Order string `json:"order,omitempty"`
	// Ready is for a nondeterministic row whose template chooses among several ready cases: the
	// ids (rt.Chose arguments) of the cases that are ready, from which the language may take any.
	// The run check (harness/truth) fails when a run takes another one.
	Ready []int `json:"ready,omitempty"`
	// FlowReason says why a row has no value-flow truth (DESIGN.md §4.1, "Rows without a
	// meaning entry"): one of FlowReasons. Empty on a row that has a meaning entry, on
	// an n/a row (its reason is the n/a reason) and on a todo row (it has no template yet).
	FlowReason string `json:"flow_reason,omitempty"`
	// FlowSameAs is for a same-path row: the ids (Kind#variant, or Kind) of the rows whose flow
	// covers its value path, as a structural n/a row names the rows that contain it. Each must
	// be a row of the same language with a meaning entry (CheckFlowSameAs).
	FlowSameAs []string `json:"flow_same_as,omitempty"`
	// StringReason says why a row that has value-flow truth has no `type: string` flow: one of
	// StringReasons. Only on a row with a meaning entry and no string flow (CheckStringReasons).
	StringReason string `json:"string_reason,omitempty"`
	// Fixtures and Grep are for trap rows only. A trap row either has a template of its own
	// (then its fixture is <kind> as for any row) or points at the fixtures of other rows
	// that show it (Fixtures, fixture ids; Template stays empty and nothing is generated).
	// Grep is a regexp the code of every pointed-at fixture has to match (harness/traps).
	Fixtures []string `json:"fixtures,omitempty"`
	// FixtureImplicit gives a pointed-at fixture its own expected implicit-call kinds (possibly
	// none) in place of the row's ImplicitCalls, so a fixture that has the trap's syntax but not
	// the call stays listed.
	FixtureImplicit map[string][]string `json:"fixture_implicit,omitempty"`
	Grep            string              `json:"grep,omitempty"`
}

// ComboKinds returns the kinds a combos fixture of the row resolves its implicit calls with: ImplicitCalls, then FlowImplicitCalls.
func (r Row) ComboKinds() []string {
	out := append([]string{}, r.ImplicitCalls...)
	for _, k := range r.FlowImplicitCalls {
		if !slices.Contains(out, k) { // a kind twice would make two kinds claim one call
			out = append(out, k)
		}
	}
	return out
}

// Generated reports whether the row has a fixture: a template row, or a nondeterministic one
// (a template whose run-scope order the language does not decide, DESIGN.md §2.1).
func (r Row) Generated() bool { return r.State == "template" || r.State == "nondeterministic" }

// Pointer reports whether the row shows its trap in fixtures of other rows.
func (r Row) Pointer() bool { return len(r.Fixtures) > 0 }

// Expected returns the implicit-call kinds the fixture f of a pointer row has to show.
func (r Row) Expected(f string) []string {
	if k, ok := r.FixtureImplicit[f]; ok {
		return k
	}
	return r.ImplicitCalls
}

// ExpectedKinds returns every kind expected in some fixture of the row, in order of first use.
func (r Row) ExpectedKinds() []string {
	var out []string
	seen := map[string]bool{}
	add := func(ks []string) {
		for _, k := range ks {
			if !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	if !r.Pointer() {
		add(r.ImplicitCalls)
		return out
	}
	for _, f := range r.Fixtures {
		add(r.Expected(f))
	}
	return out
}

// ID is the row's name in messages: kind or kind#variant.
func (r Row) ID() string {
	if r.Variant == "-" {
		return r.Kind
	}
	return r.Kind + "#" + r.Variant
}

// FlowReasons is the fixed set of reasons for a row without value-flow truth (DESIGN.md §4.1).
var FlowReasons = []string{"no-value", "same-path", "nondeterministic", "trap", "todo"}

// weakReasons are reasons that say nothing (DESIGN.md §5); "hard" is not a reason.
var weakReasons = map[string]bool{"hard": true, "complex": true, "difficult": true}

// Parse decodes a table; unknown fields are an error.
func Parse(data []byte) ([]Row, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var rows []Row
	if err := dec.Decode(&rows); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("unexpected content after the table array")
	}
	return rows, nil
}

// Load reads a table file.
func Load(path string) ([]Row, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rows, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rows, nil
}

// ParseKinds reads the lines of a kinds.txt.
func ParseKinds(data []byte) []string {
	var kinds []string
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			kinds = append(kinds, l)
		}
	}
	return kinds
}

// LoadKinds reads a kinds.txt file.
func LoadKinds(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseKinds(data), nil
}

// Validate checks the table against the listed kinds and returns every problem, sorted.
func Validate(rows []Row, kinds []string) []string {
	var errs []string
	listed := map[string]bool{}
	for _, k := range kinds {
		listed[k] = true
	}
	seen := map[string]bool{}
	grammar := map[string]bool{}
	handKind := map[string]bool{}   // kinds with a hand-split variant row
	handReason := map[string]bool{} // ... of which some row gives the reason
	unsplit := map[string]bool{}    // kinds with a - row
	count := map[string]int{}       // rows per kind
	for _, r := range rows {
		if !seen[r.ID()] {
			count[r.Kind]++
		}
		if r.Variant == "-" {
			unsplit[r.Kind] = true
		}
		id := r.ID()
		bad := func(format string, a ...any) { errs = append(errs, id+": "+fmt.Sprintf(format, a...)) }
		if r.Kind == "" || r.Variant == "" {
			bad("empty kind or variant (use - for no variant)")
		}
		if seen[id] {
			bad("duplicate row")
		}
		seen[id] = true
		if !oneOf(r.Split, "machine", "hand") {
			bad("unknown split %q", r.Split)
		}
		if !oneOf(r.Source, "grammar", "trap") {
			bad("unknown source %q", r.Source)
		}
		if !oneOf(r.State, "template", "nondeterministic", "todo", "n/a") {
			bad("unknown state %q", r.State)
		}
		if r.FlowReason != "" {
			if r.State == "n/a" {
				bad("flow_reason %q on an n/a row (its reason is the n/a reason)", r.FlowReason)
			} else if !oneOf(r.FlowReason, FlowReasons...) {
				bad("flow_reason %q is not one of %v", r.FlowReason, FlowReasons)
			}
		}
		if r.State == "nondeterministic" {
			if r.Template == "" || r.Pointer() {
				bad("a nondeterministic row has a template of its own")
			}
			if r.Order != "" {
				bad("a nondeterministic row has no forced order")
			}
			if strings.TrimSpace(r.Reason) == "" {
				bad("nondeterministic without a reason (what the language does not decide)")
			}
		}
		if len(r.Ready) > 0 && r.State != "nondeterministic" {
			bad("ready is for a nondeterministic row")
		}
		if r.Arch != "" && (r.Arch != "x86_64" || r.State != "template" || r.Source != "grammar") {
			bad("arch is %q only, on a grammar template row", "x86_64")
		}
		if r.Order != "" && (r.Order != "forced" || r.State != "template") {
			bad("order is %q only on a template row", "forced")
		}
		if r.Source == "grammar" && (r.Pointer() || r.Grep != "") {
			bad("fixtures and grep are for trap rows")
		}
		if r.Pointer() && (r.State != "template" || r.Template != "") {
			bad("a row with fixtures has state template and no template of its own")
		}
		for f := range r.FixtureImplicit {
			listed := false
			for _, g := range r.Fixtures {
				listed = listed || g == f
			}
			if !listed {
				bad("fixture_implicit names %s, which is not in fixtures", f)
			}
		}
		if r.Grep != "" && !r.Pointer() {
			bad("grep needs fixtures")
		}
		if r.Grep != "" {
			if _, err := regexp.Compile(r.Grep); err != nil {
				bad("grep: %v", err)
			}
		}
		if r.Source == "grammar" {
			grammar[r.Kind] = true
			if !listed[r.Kind] {
				bad("kind is not in kinds.txt")
			}
		}
		if r.State == "n/a" {
			t := strings.ToLower(strings.Trim(strings.TrimSpace(r.Reason), ".!"))
			switch {
			case t == "":
				bad("n/a without a reason")
			case weakReasons[t]:
				bad("n/a reason %q is not a reason", r.Reason)
			}
			if f, marked := Experiment(r.Reason); marked && f == "" {
				bad("n/a reason %q starts with experimental but not in the form %q", r.Reason, "experimental <flag>: <reason>")
			}
		}
		if r.Split == "hand" && r.Variant != "-" {
			handKind[r.Kind] = true
			if strings.TrimSpace(r.Reason) != "" {
				handReason[r.Kind] = true
			}
		}
	}
	for k := range unsplit {
		if count[k] > 1 {
			errs = append(errs, k+": has both an unsplit - row and variant rows")
		}
	}
	for _, k := range kinds {
		if !grammar[k] {
			errs = append(errs, k+": listed kind has no source=grammar row")
		}
	}
	for k := range handKind {
		if !handReason[k] {
			errs = append(errs, k+": hand split has no reason on any of its rows")
		}
	}
	sort.Strings(errs)
	return errs
}

func oneOf(s string, set ...string) bool {
	for _, v := range set {
		if s == v {
			return true
		}
	}
	return false
}
