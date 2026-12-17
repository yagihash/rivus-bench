package coverage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/combos"
)

// ComboRow is one cell of the matrix: a base row in one context.
type ComboRow struct {
	ID      string `json:"id"` // <lang>-<fixture>@<ctx>
	Kind    string `json:"kind"`
	Variant string `json:"variant"`
	Fixture string `json:"fixture"`
	Ctx     string `json:"ctx"`
	State   string `json:"state"` // template | n/a | todo
	Reason  string `json:"reason"`
	// Arch is the machine the cell's truth is taken on: the `arch` of its base row (docs/SPEC.md §3), for a fixture that has `asm!(`.
	Arch      string `json:"arch,omitempty"`
	Reps      int    `json:"reps"`
	FlowRows  int    `json:"flow_rows"`
	CallsRows int    `json:"calls_rows"`
}

// ComboCounts is the summary of one language: the cells per state and the counts of §1.
type ComboCounts struct {
	Template  int `json:"template"`
	NA        int `json:"na"`
	Todo      int `json:"todo"`
	Cells     int `json:"cells"`
	BaseRows  int `json:"base_rows"`
	Reps      int `json:"reps"`
	FlowRows  int `json:"flow_rows"`
	CallsRows int `json:"calls_rows"`
}

// ComboLang is the "combos" entry of one language in coverage.json.
type ComboLang struct {
	Contexts []string `json:"contexts"`
	// NotBuilt (return direction only) names the contexts that have no return template yet; they are left out of
	// Contexts, Rows and Counts.
	NotBuilt []string    `json:"not_built,omitempty"`
	Rows     []ComboRow  `json:"rows"`
	Counts   ComboCounts `json:"counts"`
}

// markComboArch sets Arch on the cells of the fixtures whose base row has one (arch maps a fixture id to it). A nil matrix is left alone.
func markComboArch(cl *ComboLang, arch map[string]string) {
	if cl == nil {
		return
	}
	for i := range cl.Rows {
		cl.Rows[i].Arch = arch[cl.Rows[i].Fixture]
	}
}

// naReasons reads templates/<lang>/combos/na.json: {"<ctx>": "reason"} for a whole context, or
// {"<fixture>@<ctx>": "reason"} for one cell. A missing file is empty.
func naReasons(root, lang string) (map[string]string, error) {
	return readFlat(filepath.Join(root, "templates", lang, "combos", "na.json"))
}

func readFlat(p string) (map[string]string, error) {
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	m := map[string]string{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return m, nil
}

// countRows counts the rows of a truth file for ctx by their "ctx" field. A line without one is an error: every
// combos truth row has a ctx. A missing file is 0.
func countRows(path, ctx string) (int, error) { return countRowsDir(path, ctx, nil) }

// countRowsDir is countRows that, with ret set, counts only the rows of that direction: dir "ret" (true) or none (false). The async
// tree (G18) has both directions in its files.
func countRowsDir(path, ctx string, ret *bool) (int, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0, nil
	} else if err != nil {
		return 0, err
	}
	n := 0
	for _, l := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		if len(l) == 0 {
			continue
		}
		var r struct {
			Ctx string `json:"ctx"`
			Dir string `json:"dir"`
		}
		if err := json.Unmarshal(l, &r); err != nil {
			return 0, fmt.Errorf("%s: %w", path, err)
		}
		if r.Ctx == "" {
			return 0, fmt.Errorf("%s: a truth row has no ctx field: %s", path, l)
		}
		if r.Ctx == ctx && (ret == nil || (r.Dir == "ret") == *ret) {
			n++
		}
	}
	return n, nil
}

// hasReturnTruth reports whether a truth file of dir has a row of context ctx. A missing dir has none.
func hasReturnTruth(dir, ctx string) (bool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return false, err
	}
	for _, f := range files {
		n, err := countRows(f, ctx)
		if err != nil || n > 0 {
			return n > 0, err
		}
	}
	return false, nil
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

// pkgBuilt tells whether the fixture id has a committed fixture and flow truth in the tree at base (combos/<lang> for the argument direction,
// combos/<lang>/return for the return one): the test of a `pkg` cell being a template, which every matrix uses.
func pkgBuilt(base, id string) bool {
	return exists(filepath.Join(base, "fixtures", id)) && exists(filepath.Join(base, "truth", id+".flow.jsonl"))
}

// buildCombos computes the matrix of one language from combos/<lang>/reps.json and the committed tree.
// names maps a fixture id to the kind and variant of its row.
func buildCombos(root, lang string, names map[string][2]string) (*ComboLang, error) {
	return buildMatrix(root, lang, names, false)
}

// buildComboRet is the matrix of the return direction: the same cells with the ids <cell>:ret,
// filled from combos/<lang>/return. A cell inherits the n/a of its G13 cell; the fixtures of templates/<lang>/combos/ret/na.json
// (form X) are n/a in every context.
func buildComboRet(root, lang string, names map[string][2]string) (*ComboLang, error) {
	return buildMatrix(root, lang, names, true)
}

func buildMatrix(root, lang string, names map[string][2]string, ret bool) (*ComboLang, error) {
	reps, err := combos.Read(root, lang)
	if err != nil {
		return nil, err
	}
	na, err := naReasons(root, lang)
	if err != nil {
		return nil, err
	}
	var retNA map[string]string
	suffix, dir := "", ""
	if ret {
		suffix, dir = ":ret", "return"
		if retNA, err = readFlat(filepath.Join(root, "templates", lang, "combos", "ret", "na.json")); err != nil {
			return nil, err
		}
	}
	out := &ComboLang{Contexts: []string{}, Rows: []ComboRow{}}
	ctxs := combos.BaseContexts(lang) // G17's, G18's and G22's contexts have their own matrices (buildComboXmod, buildComboAsync, buildComboDyn)
	if ret {
		// A context is part of the return matrix once its return template exists. A context that is n/a as a whole
		// (inherited from G13) stays, whatever its template.
		var built []combos.Context
		for _, c := range ctxs {
			_, wholeNA := na[c.Name]
			if c.NA != "" || wholeNA || exists(filepath.Join(root, "templates", lang, "combos", "ret", c.Name+".tmpl")) {
				built = append(built, c)
			} else {
				if have, err := hasReturnTruth(filepath.Join(root, "combos", lang, "return", "truth"), c.Name); err != nil {
					return nil, err
				} else if have {
					return nil, fmt.Errorf("combos/%s/return holds truth for context %q, but templates/%s/combos/ret/%s.tmpl does not exist (and the context is not n/a): the committed return cells would vanish from the coverage", lang, c.Name, lang, c.Name)
				}
				out.NotBuilt = append(out.NotBuilt, c.Name)
			}
		}
		ctxs = built
	}
	for _, c := range ctxs {
		out.Contexts = append(out.Contexts, c.Name)
	}
	ids := make([]string, 0, len(reps))
	for id := range reps {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := names[ids[i]], names[ids[j]]
		if a != b {
			return a[0] < b[0] || a[0] == b[0] && a[1] < b[1]
		}
		return ids[i] < ids[j]
	})
	base := filepath.Join(root, "combos", lang, dir)
	c := &out.Counts
	for _, id := range ids {
		r := reps[id]
		nr := 0
		for _, s := range []string{r.E, r.I, r.C} {
			if s != "" {
				nr++
			}
		}
		kind, variant := names[id][0], names[id][1]
		if kind == "" {
			return nil, fmt.Errorf("combos/%s/reps.json: fixture %q has no row with that fixture in templates/%s/rows", lang, id, lang)
		}
		c.BaseRows++
		c.Reps += nr
		flowPath := filepath.Join(base, "truth", id+".flow.jsonl")
		for _, ctx := range ctxs {
			cr := ComboRow{ID: lang + "-" + id + "@" + ctx.Name + suffix, Kind: kind, Variant: variant, Fixture: id, Ctx: ctx.Name, Reps: nr}
			reason, isNA := na[id+"@"+ctx.Name]
			if !isNA {
				reason, isNA = na[ctx.Name]
			}
			if !isNA {
				reason, isNA = retNA[id]
			}
			if !isNA && ctx.NA != "" {
				reason, isNA = ctx.NA, true
			}
			switch {
			case isNA:
				cr.State, cr.Reason = "n/a", strings.TrimPrefix(reason, "n/a: ")
				c.NA++
			case pkgBuilt(base, id):
				cr.State = "template"
				if cr.FlowRows, err = countRows(flowPath, ctx.Name); err != nil {
					return nil, err
				}
				if cr.CallsRows, err = countRows(filepath.Join(base, "truth", id+".calls.jsonl"), ctx.Name); err != nil {
					return nil, err
				}
				c.Template++
			default:
				cr.State = "todo"
				c.Todo++
			}
			c.FlowRows += cr.FlowRows
			c.CallsRows += cr.CallsRows
			c.Cells++
			out.Rows = append(out.Rows, cr)
		}
	}
	return out, nil
}

// buildComboXmod is the matrix of the G17 contexts: the cells <lang>-<fixture>@xmod (and @xwork, Go only) of every fixture of reps.json,
// filled from combos/<lang>/xmod. It is nil while the language has no such tree. A cell is n/a when templates/<lang>/combos/xmod/na.json
// says so (<fixture>@<ctx> or <ctx>) or its pkg cell is n/a (the same state and reason: xmod does not widen the reps), template when the
// tree has rows of its ctx, else todo (with the reason of xmod/todo.json, same keys, if any).
func buildComboXmod(root, lang string, names map[string][2]string) (*ComboLang, error) {
	ctxs := []string{"xmod"}
	if lang == "go" {
		ctxs = append(ctxs, "xwork")
	}
	return buildComboTree(root, lang, names, "xmod", append(ctxs, combos.XmodPickedContexts(lang)...), false)
}

// buildComboAsync is the matrix of the G18 contexts: the cells <lang>-<fixture>@<ctx> and <lang>-<fixture>@<ctx>:ret of the contexts the
// language has (combos.AsyncContexts), from combos/<lang>/async, in the same shape as buildComboXmod. A cell is also n/a when its ctx
// (`<ctx>`, `<ctx>:ret`, or `<fixture>@<ctx>`, `<fixture>@<ctx>:ret`) is in templates/<lang>/combos/async/na.json, or, for the return
// direction, its fixture is in templates/<lang>/combos/ret/na.json.
func buildComboAsync(root, lang string, names map[string][2]string) (*ComboLang, error) {
	return buildComboTree(root, lang, names, "async", combos.AsyncContexts(lang), true)
}

// buildComboDyn is the matrix of the G22 contexts: the cells <lang>-<fixture>@<ctx> and @<ctx>:ret of the dyn contexts the language has
// (combos.DynContexts), from combos/<lang>/dyn, in the same shape as buildComboAsync.
func buildComboDyn(root, lang string, names map[string][2]string) (*ComboLang, error) {
	return buildComboTree(root, lang, names, "dyn", combos.DynContexts(lang), true)
}

// buildComboNest is the matrix of the G23 contexts: the cells <lang>-<fixture>@<outer>+<inner> and @<outer>+<inner>:ret of the ordered pairs the
// language has (combos.NestContexts), for the fixtures of templates/<lang>/combos/nest/fixtures.json, from combos/<lang>/nest, in the same shape as
// buildComboAsync. A pair that the language lacks has no column; a fixture whose `pkg` cell is n/a or todo has that state in every pair.
func buildComboNest(root, lang string, names map[string][2]string) (*ComboLang, error) {
	return buildComboTree(root, lang, names, "nest", combos.NestContexts(lang), true)
}

// buildComboTry is the matrix of the TRY-a contexts: the cells <lang>-<fixture>@<ctx> of the try contexts the language has (combos.TryContexts),
// for the fixtures of templates/<lang>/combos/try/fixtures.json, from combos/<lang>/try, in the argument direction only. A cell that the
// language cannot write is n/a in templates/<lang>/combos/try/na.json, with its reason.
func buildComboTry(root, lang string, names map[string][2]string) (*ComboLang, error) {
	return buildComboTree(root, lang, names, "try", combos.TryContexts(lang), false)
}

// buildComboTree is buildComboXmod and buildComboAsync: tree is the directory below combos/<lang>, ctxs the contexts of the matrix; with
// both set the cells come in the two directions (the id of the return one ends in :ret), counted by the `dir` of the rows.
func buildComboTree(root, lang string, names map[string][2]string, tree string, ctxs []string, both bool) (*ComboLang, error) {
	base := filepath.Join(root, "combos", lang, tree)
	if !exists(base) {
		return nil, nil
	}
	reps, err := combos.Read(root, lang)
	if err != nil {
		return nil, err
	}
	na, err := naReasons(root, lang)
	if err != nil {
		return nil, err
	}
	xna, err := readFlat(filepath.Join(root, "templates", lang, "combos", tree, "na.json"))
	if err != nil {
		return nil, err
	}
	xtodo, err := readFlat(filepath.Join(root, "templates", lang, "combos", tree, "todo.json"))
	if err != nil {
		return nil, err
	}
	retNA, err := readFlat(filepath.Join(root, "templates", lang, "combos", "ret", "na.json"))
	if err != nil {
		return nil, err
	}
	if tree == combos.TreeNest || tree == combos.TreeTry { // the nest and try fixtures are a pick of the representatives: the E one and its control
		pick, err := combos.PickedFixtures(root, lang, tree)
		if err != nil {
			return nil, err
		}
		for id, r := range reps {
			if _, ok := pick[id]; !ok {
				delete(reps, id)
			} else {
				reps[id] = combos.Rep{E: r.E, C: r.C}
			}
		}
	}
	var xpick map[string]string // the fixtures that have the picked xmod contexts
	if tree == "xmod" {
		if xpick, err = combos.XmodFixtures(root, lang); err != nil {
			return nil, err
		}
	}
	out := &ComboLang{Contexts: ctxs, Rows: []ComboRow{}}
	suffixes := []string{""}
	if both {
		suffixes = append(suffixes, ":ret")
	}
	ids := make([]string, 0, len(reps))
	for id := range reps {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := names[ids[i]], names[ids[j]]
		if a != b {
			return a[0] < b[0] || a[0] == b[0] && a[1] < b[1]
		}
		return ids[i] < ids[j]
	})
	c := &out.Counts
	for _, id := range ids {
		r := reps[id]
		nr := 0
		for _, s := range []string{r.E, r.I, r.C} {
			if s != "" {
				nr++
			}
		}
		if names[id][0] == "" {
			return nil, fmt.Errorf("combos/%s/reps.json: fixture %q has no row with that fixture in templates/%s/rows", lang, id, lang)
		}
		c.BaseRows++
		c.Reps += nr
		flowPath := filepath.Join(base, "truth", id+".flow.jsonl")
		// A fixture whose pkg cell is todo is todo in every context of the tree, as one whose pkg cell is n/a is n/a (SPEC §7): the
		// argument cells follow the pkg cell of combos/<lang>, the :ret cells the pkg cell of combos/<lang>/return.
		pkgTodo := !pkgBuilt(filepath.Join(root, "combos", lang), id)
		pkgRetTodo := !pkgBuilt(filepath.Join(root, "combos", lang, "return"), id)
		for _, ctx := range out.Contexts {
			if tree == "xmod" && combos.IsXmodPicked(ctx) && xpick[id] == "" {
				continue // the picked contexts have cells for the picked fixtures only
			}
			for _, sfx := range suffixes {
				if sfx == ":ret" && (tree == "async" || tree == "dyn") && !exists(combos.TreeTemplatePath(root, lang, tree, ctx, true)) {
					if id == ids[0] { // no return template yet: the context has no return cells, as in the return direction of G14 (NotBuilt)
						out.NotBuilt = append(out.NotBuilt, ctx+sfx)
					}
					continue
				}
				cr := ComboRow{ID: lang + "-" + id + "@" + ctx + sfx, Kind: names[id][0], Variant: names[id][1], Fixture: id, Ctx: ctx, Reps: nr}
				reason, isNA := xna[id+"@"+ctx+sfx]
				if !isNA {
					reason, isNA = xna[ctx+sfx]
				}
				if !isNA {
					reason, isNA = na[id+"@pkg"]
				}
				if !isNA {
					reason, isNA = na["pkg"]
				}
				if !isNA && sfx != "" {
					reason, isNA = retNA[id]
				}
				if n, err := countRowsDir(flowPath, ctx, retFlag(both, sfx)); err != nil {
					return nil, err
				} else if isNA {
					cr.State, cr.Reason = "n/a", strings.TrimPrefix(reason, "n/a: ")
					c.NA++
				} else if cr.FlowRows = n; n > 0 && !(sfx == "" && pkgTodo || sfx != "" && pkgRetTodo) {
					cr.State = "template"
					if cr.CallsRows, err = countRowsDir(filepath.Join(base, "truth", id+".calls.jsonl"), ctx, retFlag(both, sfx)); err != nil {
						return nil, err
					}
					c.Template++
				} else {
					cr.State, cr.Reason = "todo", xtodo[id+"@"+ctx+sfx]
					if cr.Reason == "" {
						cr.Reason = xtodo[ctx+sfx]
					}
					c.Todo++
				}
				c.FlowRows += cr.FlowRows
				c.CallsRows += cr.CallsRows
				c.Cells++
				out.Rows = append(out.Rows, cr)
			}
		}
	}
	return out, nil
}

// retFlag is the direction countRowsDir counts: none (any) for a tree of one direction, else by the cell's suffix.
func retFlag(both bool, sfx string) *bool {
	if !both {
		return nil
	}
	ret := sfx == ":ret"
	return &ret
}

func (r ComboRow) name() string {
	if r.Variant == "-" || r.Variant == "" {
		return r.Kind
	}
	return r.Kind + " " + r.Variant
}

func (c ComboCounts) line() string {
	return fmt.Sprintf("%d base rows, %d cells: %d template, %d n/a, %d todo; %d reps, %d flow rows, %d calls rows.",
		c.BaseRows, c.Cells, c.Template, c.NA, c.Todo, c.Reps, c.FlowRows, c.CallsRows)
}

// combosSection renders the "Contexts (G13)" section; it is empty when no language has a combos tree.
func combosSection(sum Summary) string {
	return matrixSection(sum.Combos, "Contexts (G13)", "Each base row of combos/<lang>/reps.json in each context.")
}

// combosRetSection renders the "Contexts, return direction (G14)" section, in the same shape.
func combosRetSection(sum Summary) string {
	return matrixSection(sum.CombosRet, "Contexts, return direction (G14)", "The same cells in the return direction: the callee returns the value and the caller passes it to the sink (cells `<fixture>@<ctx>:ret`, from combos/<lang>/return).")
}

// combosXmodSection renders the "Contexts, other module (G17)" section, in the same shape.
func combosXmodSection(sum Summary) string {
	return matrixSection(sum.CombosXmod, "Contexts, other module (G17)", "The callee is in another module with its own manifest (cells `<fixture>@xmod` and, for Go, `<fixture>@xwork`, from combos/<lang>/xmod).")
}

// combosAsyncSection renders the "Contexts, async (G18)" section, in the same shape.
func combosAsyncSection(sum Summary) string {
	return matrixSection(sum.CombosAsync, "Contexts, async (G18)", "The body of the construct runs inside an async or concurrent callee (cells `<fixture>@<ctx>` and `<fixture>@<ctx>:ret`, from combos/<lang>/async; Dart `await`, `then`, `listen`, `listen-async`, `awaitfor`, Go `go`, `chan`, `wg`, Rust `thread`, `mpsc`, `scope`).")
}

// combosDynSection renders the "Contexts, dynamic call (G22)" section, in the same shape.
func combosDynSection(sum Summary) string {
	return matrixSection(sum.CombosDyn, "Contexts, dynamic call (G22)", "The callee is reached by a dynamic call (cells `<fixture>@<ctx>` and `<fixture>@<ctx>:ret`, from combos/<lang>/dyn; Dart `dynamic-call`, `dynamic-fn`, `fn-apply`, Go `reflect-call`, `reflect-method`, `reflect-index`, Rust `any-downcast`, `any-method`).")
}

// combosNestSection renders the "Contexts, nested (G23)" section, in the same shape.
func combosNestSection(sum Summary) string {
	return matrixSection(sum.CombosNest, "Contexts, nested (G23)", "A context inside another (cells `<fixture>@<outer>+<inner>` and `<fixture>@<outer>+<inner>:ret`, from combos/<lang>/nest; the pairs of `call`, `generic`, `iface` and `closure`, `field` and `ref` with `closure` and `iface`, and `closure`, `iface` and `generic` with themselves).")
}

// combosTrySection renders the "Contexts, try (TRY-a)" section, in the same shape.
func combosTrySection(sum Summary) string {
	return matrixSection(sum.CombosTry, "Contexts, try (TRY-a)", "The body of the construct sits inside exception handling (cells `<fixture>@<ctx>`, from combos/<lang>/try, argument direction only; `try-rethrow`, `try-swallow`, `try-return`, `try-finally`, and Rust's `try-rethrow-q`).")
}

func matrixSection(m map[string]*ComboLang, title, intro string) string {
	var b, nb strings.Builder
	for _, l := range Langs {
		if cl := m[l.Lang]; cl != nil && len(cl.NotBuilt) > 0 {
			fmt.Fprintf(&nb, "- %s: %s\n", l.Title, strings.Join(cl.NotBuilt, ", "))
		}
	}
	for _, l := range Langs {
		cl := m[l.Lang]
		if cl == nil || len(cl.Rows) == 0 && len(cl.NotBuilt) == 0 {
			continue
		}
		if b.Len() == 0 {
			fmt.Fprintf(&b, "\n## %s\n\n%s A cell is `template` (fixture and truth are committed), `n/a: <reason>` or `todo`.\n", title, intro)
			if nb.Len() > 0 {
				fmt.Fprintf(&b, "\nContexts not built yet (no return template; they are not in the matrix below):\n\n%s", nb.String())
			}
		}
		if len(cl.Rows) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n### %s\n\n%s\n\n| Row | %s |\n|---|%s\n", l.Title, cl.Counts.line(), strings.Join(cl.Contexts, " | "), strings.Repeat("---|", len(cl.Contexts)))
		for i := 0; i < len(cl.Rows); i += len(cl.Contexts) {
			row := cl.Rows[i : i+len(cl.Contexts)]
			fmt.Fprintf(&b, "| `%s` |", cell(row[0].name()))
			for _, r := range row {
				s := r.State
				if s == "n/a" {
					s += ": " + r.Reason
				}
				b.WriteString(" " + cell(s) + " |")
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// CheckCombosNoTodo is the combos part of check-grammar --no-todo: it reads the cells the same way the Contexts
// sections and coverage.json do (BuildSummary), and returns one problem for each cell of lang, in the argument
// direction (<fixture>@<ctx>) and in the return direction (<fixture>@<ctx>:ret), that is todo or n/a without a reason.
// A context listed in not_built has no cells, so it is not reported. The G17 cells (xmod, xwork) are not checked: a todo with its reason
// is their state for what a language does not cover yet. The G18 cells (async), the G22 ones (dyn) and the G23 ones (nest) are checked like the others: no exception.
func CheckCombosNoTodo(root, lang string) []string {
	sum, err := BuildSummary(root)
	if err != nil {
		return []string{err.Error()}
	}
	return append(append(append(append(append(checkComboCells(sum.Combos[lang]), checkComboCells(sum.CombosRet[lang])...), checkComboCells(sum.CombosAsync[lang])...), checkComboCells(sum.CombosDyn[lang])...), checkComboCells(sum.CombosNest[lang])...), checkComboCells(sum.CombosTry[lang])...)
}

func checkComboCells(cl *ComboLang) []string {
	var errs []string
	if cl == nil {
		return nil
	}
	for _, r := range cl.Rows {
		if m := noTodoProblem("combos", r.ID, r.State, r.Reason, false); m != "" {
			errs = append(errs, m)
		}
	}
	return errs
}
