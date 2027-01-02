package library

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/pairs"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// The take of the library set, for the placement main. Like the codegen set it is a package of its own: harness/truth is used and not
// changed. The given main of a fixture is built from copies wrapped to record how each call ends, and run with its func main renamed:
// the driver runs each of its unit functions by itself, so that what a sink gets belongs to a unit, and the renamed main, once for each
// source value. The runs decide:
//
//   - the main calls every unit function, and each of them enters the library's Run<F>, whose source the row records, and emit<F>;
//   - the sink of a flow changes with the source's value (axes.CheckRun);
//   - the sink of a ctrl and of a ctrl2 gets nothing. That nothing is not empty: the same library text, or all but one line of it, reaches
//     the sink on the flow's unit.
//
// The rows are read from the library's source (rows); the call log is used for the checks above only, there is no calls truth.

// libFile and mainFile are the files of the library and of the given main below the fixture's directory, in the placement main.
const (
	libFile  = "gate/gate.go"
	mainFile = "start/main.go"
)

// Row is a flow row of the truth as the take writes it: the base fields (docs/SPEC.md §2.3) and no other.
type Row struct {
	Fixture  string `json:"fixture"`
	Flow     bool   `json:"flow"`
	Func     string `json:"func"`
	ID       string `json:"id"`
	Implicit bool   `json:"implicit"`
	Sink     string `json:"sink"`
	Source   string `json:"source"`
	Type     string `json:"type"`
}

// unit is one unit of a fixture's library: its type, its role and its name ({F}).
type unit struct{ typ, role, name string }

// units are the units of a fixture of lang, in the order the generator writes them.
func units(lang string) []unit {
	var out []unit
	for _, typ := range types {
		s, _ := axes.SlotsOf(lang, typ)
		for _, role := range roles {
			out = append(out, unit{typ, role, role + s.N})
		}
	}
	return out
}

// mainFunc is the function of the given main that uses the unit.
func (u unit) mainFunc() string { return strings.ToLower(u.role) + strings.TrimPrefix(u.name, u.role) }

// run and emit are the functions of the unit that hold its source and its sink.
func (u unit) run() string  { return "Run" + u.name }
func (u unit) emit() string { return "emit" + u.name }

// Take takes the truth of the cells of the plan of lang whose id matches one of the globs only (all when it is empty); the files of the
// others are copied from the committed truth, so that the result is the whole directory. The files are <id>.flow.jsonl. It is Go so far.
// A glob that is malformed or matches no cell is an error.
func Take(root, lang string, only []string) (map[string][]byte, error) {
	if lang != "go" {
		return nil, fmt.Errorf("library: no take for -lang %q yet", lang)
	}
	cells := PlanFor(lang)
	if err := checkGlobs(cells, only); err != nil {
		return nil, err
	}
	if _, errs := load(root, lang, cells); len(errs) > 0 { // refuses a placement that is not generated
		return nil, errors.New(strings.Join(errs, "\n"))
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	// The overlay names files by path, which has to be the one the go command sees.
	if abs, err = filepath.EvalSymlinks(abs); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "take-library-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	files := map[string][]byte{}
	errs := make([]error, len(cells))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // the builds are the heavy part: a few at a time
	for i, c := range cells {
		name := c.ID() + ".flow.jsonl"
		if len(only) > 0 && !slices.ContainsFunc(only, func(g string) bool { ok, _ := path.Match(g, c.ID()); return ok }) {
			b, err := os.ReadFile(filepath.Join(TruthDir(root, lang), name))
			if err != nil && !os.IsNotExist(err) {
				return nil, err
			}
			if err == nil {
				mu.Lock()
				files[name] = b
				mu.Unlock()
			}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			b, err := takeFixture(abs, lang, c.ID(), filepath.Join(tmp, c.ID()))
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs[i] = fmt.Errorf("library %s: %w", c.ID(), err)
				return
			}
			files[name] = b
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return files, nil
}

// checkGlobs fails on the first glob that is malformed or matches the id of no cell, so that a typing error is not a take of nothing.
func checkGlobs(cells []Cell, globs []string) error {
	for _, g := range globs {
		if _, err := path.Match(g, ""); err != nil {
			return fmt.Errorf("-only %q: %w", g, err)
		}
		if !slices.ContainsFunc(cells, func(c Cell) bool { ok, _ := path.Match(g, c.ID()); return ok }) {
			return fmt.Errorf("-only %q: no fixture matches", g)
		}
	}
	return nil
}

func takeFixture(root, lang, id, tmp string) ([]byte, error) {
	bin, err := goBuildMain(root, id, tmp)
	if err != nil {
		return nil, fmt.Errorf("the given main: %w", err)
	}
	obs, strs, log, err := truth.GoLang.FlowCalls(bin, truth.FlowSources)
	if err != nil {
		return nil, fmt.Errorf("the given main: %w", err)
	}
	if err := checkMain(units(lang), obs, strs, log); err != nil {
		return nil, fmt.Errorf("the given main: %w", err)
	}
	return rows(root, lang, id)
}

// checkMain is the check of the runs of the given main: its func main calls each unit function, each unit function enters the
// library's Run<F> and emit<F>, and by the unit's role the sink follows the source (Flow) or gets nothing (Ctrl, Ctrl2).
func checkMain(us []unit, obs truth.FlowObs, strs truth.FlowStrObs, log map[string][]rt.Call) error {
	want := map[string]bool{"main": true}
	for _, u := range us {
		fn := u.mainFunc()
		want[fn] = true
		if !entered(log["main"], mainFile, fn) {
			return fmt.Errorf("main never calls %s, so the given main does not use the unit", fn)
		}
		for _, f := range []string{u.run(), u.emit()} {
			if !entered(log[fn], libFile, f) {
				return fmt.Errorf("%s never enters the library's %s, so it does not show what the main does with the setting", fn, f)
			}
		}
		if u.role != "Flow" {
			if err := checkSilent(fn, obs, strs); err != nil {
				return err
			}
		} else if msg := axes.CheckRun(fn, true, u.typ, obs, strs); msg != "" {
			return errors.New(msg)
		}
	}
	for fn := range obs {
		if !want[fn] {
			return fmt.Errorf("the driver ran %s, which is not a function of a unit", fn)
		}
	}
	return nil
}

// entered reports whether the log has a call of the function fn of the fixture file.
func entered(log []rt.Call, file, fn string) bool {
	return slices.ContainsFunc(log, func(c rt.Call) bool {
		return strings.HasPrefix(c.Callee, file+":") && strings.HasSuffix(c.Callee, " "+fn)
	})
}

// checkSilent fails unless the variant fn was run with every source value and no sink got anything in any run.
func checkSilent(fn string, obs truth.FlowObs, strs truth.FlowStrObs) error {
	if len(obs[fn]) != len(truth.FlowSources) {
		return fmt.Errorf("%s was not run with %d source values", fn, len(truth.FlowSources))
	}
	got := false
	for _, runs := range obs[fn] {
		got = got || slices.ContainsFunc(runs, func(t []int) bool { return len(t) > 0 })
	}
	for _, runs := range strs[fn] {
		got = got || slices.ContainsFunc(runs, func(t []string) bool { return len(t) > 0 })
	}
	if got {
		return fmt.Errorf("%s is a control but its run reaches a sink", fn)
	}
	return nil
}

// rows are the lines of the truth file of the fixture id, from the text of its library: for each unit the position of the one source call
// of Run<F> and of the one sink call of emit<F>, and flow by its role. The runs of the take are what make them true.
func rows(root, lang, id string) ([]byte, error) {
	src, err := os.ReadFile(filepath.Join(fixturesDir(root, lang), id, filepath.FromSlash(libFile)))
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, libFile, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	// one is the position of the one call of one of the names in the body of the function fn.
	one := func(fn string, names ...string) (string, error) {
		var at []string
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Name.Name != fn {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					if i, ok := c.Fun.(*ast.Ident); ok && slices.Contains(names, i.Name) {
						p := fset.Position(i.Pos())
						at = append(at, fmt.Sprintf("%s:%d:%d", libFile, p.Line, p.Column))
					}
				}
				return true
			})
		}
		if len(at) != 1 {
			return "", fmt.Errorf("%s has %d calls of %s, not one", fn, len(at), strings.Join(names, " or "))
		}
		return at[0], nil
	}
	var lines []string
	var prs []pairs.Row
	for _, u := range units(lang) {
		from, err := one(u.run(), "source", "sourceString")
		if err != nil {
			return nil, err
		}
		to, err := one(u.emit(), "sink", "sinkString")
		if err != nil {
			return nil, err
		}
		r := Row{Fixture: id, Flow: u.role == "Flow", Func: u.run(), ID: u.typ + "--" + strings.ToLower(u.role), Sink: to, Source: from, Type: u.typ}
		b, err := truth.Canon(r)
		if err != nil {
			return nil, err
		}
		lines = append(lines, string(b))
		prs = append(prs, pairs.Row{ID: r.ID, Pair: pairs.Pair{Source: from, Sink: to}, Flow: r.Flow})
	}
	if err := pairs.Check(prs); err != nil {
		return nil, err
	}
	slices.Sort(lines)
	return []byte(strings.Join(lines, "")), nil
}
