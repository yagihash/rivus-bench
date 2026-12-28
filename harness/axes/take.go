package axes

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus-bench/harness/pairs"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/truth"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// The take of the axes set. It is a package of its own, so that harness/truth (whose Go files the Rust shared input hash covers) is used
// and not changed: the build, the run of the flow functions with their call log, the resolution of the calls and the canonical lines
// are the ones of the other sets (truth.GoLang, truth.Resolve, truth.Canon).
//
// For each fixture axes/<lang>/fixtures/<axis>--<variant> the take
//  1. builds it with the end-recording wrapper and runs every pair function once for each source value (truth.FlowSources);
//  2. checks each pair by that run: the sink of the flow function changes with the source, and the sink of its control does not (and is
//     called, so that it tests something). A pair that fails is an error of the table, not truth;
//  3. reads the position of the source and of the sink of each function from the source text, and applies the position-pair rule (package
//     pairs): a control must not name the (source, sink) of a flow row of its file;
//  4. resolves the calls the runs saw. A call of an axes fixture is explicit unless the variant lists the kind of an implicit call
//     (Variant.ImplicitCalls: Rust's async-poll): an implicit call that no listed kind claims (a std function that calls back, a `go` or
//     `defer` statement) fails the take.
//
// The files are axes/<lang>/truth/<id>.flow.jsonl and <id>.calls.jsonl; the toolchain is recorded in axes/<lang>/_meta.json.

// toolchain is what the take needs of a language besides harness/truth's Lang: the build of a wrapped fixture of the set, and the
// reading of the positions of the source and sink of a function.
type toolchain struct {
	lang  truth.Lang
	build func(root, id, tmp string, wrapped []byte) (string, error)
	ends  func(src []byte, fn string) (source, sink string, err error)
	// calls is ends without the count of sinks: every source call and every sink call of the function fn (a variant with sink_in: decls
	// has none of the second in its pair functions).
	calls  func(src []byte, fn string) (sources, sinks []string, err error)
	sinkRE *regexp.Regexp // a sink call of the fixture file, for the sink of a decl'd function (declSink)
}

var toolchains = map[string]toolchain{
	"go":   {truth.GoLang, goBuild, goEnds, goCalls, goSinkRE},
	"dart": {truth.DartLang, dartBuild, dartEnds, dartCalls, dartSinkRE},
	"rust": {truth.RustLang, rustBuild, rustEnds, rustCalls, rustSinkRE},
}

// Take takes the truth of the fixtures of axes/<lang>/fixtures that match one of the globs only (all when it is empty); the files of the
// others are copied from the committed truth, so that the result is the whole directory. It is Go and Dart so far.
func Take(root, lang string, only []string) (map[string][]byte, error) {
	tc, ok := toolchains[lang]
	if !ok {
		return nil, fmt.Errorf("axes: the take of -lang %s is not written yet", lang)
	}
	tables, err := Load(TablesDir(root, lang))
	if err != nil {
		return nil, err
	}
	fixtures := Fixtures(lang, tables)
	tmp, err := os.MkdirTemp("", "take-axes-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	files := map[string][]byte{}
	errs := make([]error, len(fixtures))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // the builds are the heavy part: a few at a time
	for i, f := range fixtures {
		if len(only) > 0 && !matchAny(only, f.ID) {
			if err := keepCommitted(root, lang, f.ID, files); err != nil {
				return nil, err
			}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			flow, calls, err := takeFixture(tc, root, lang, f, tmp)
			mu.Lock()
			defer mu.Unlock()
			files[f.ID+".flow.jsonl"], files[f.ID+".calls.jsonl"], errs[i] = flow, calls, err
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
	if lang == "dart" {
		derived, err := dartDerivedCalls(root, filepath.Join("axes", "dart", "fixtures"))
		if err != nil {
			return nil, err
		}
		if err := truth.MergeDerivedCalls(files, derived); err != nil {
			return nil, err
		}
	}
	return files, nil
}

func matchAny(globs []string, id string) bool {
	for _, g := range globs {
		if ok, _ := path.Match(g, id); ok {
			return true
		}
	}
	return false
}

func keepCommitted(root, lang, id string, files map[string][]byte) error {
	for _, ext := range []string{".flow.jsonl", ".calls.jsonl"} {
		b, err := os.ReadFile(filepath.Join(Dir(root, lang), "truth", id+ext))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		files[id+ext] = b
	}
	return nil
}

// Row is a flow row of the truth as the take writes it.
type Row struct {
	Fixture  string `json:"fixture"`
	Flow     bool   `json:"flow"`
	Func     string `json:"func"`
	ID       string `json:"id"`
	Implicit bool   `json:"implicit"`
	Sink     string `json:"sink"`
	Source   string `json:"source"`
	Type     string `json:"type"`
	Axis     string `json:"axis"`
	Variant  string `json:"variant"`
	Pair     string `json:"pair"`
}

// RowID is the id of the row of a function of the pair of typ.
func RowID(typ string, flow bool) string {
	if flow {
		return typ + "--flow"
	}
	return typ + "--ctrl"
}

func takeFixture(tc toolchain, root, lang string, f Fixture, tmp string) (flow, calls []byte, err error) {
	fail := func(format string, a ...any) ([]byte, []byte, error) {
		return nil, nil, fmt.Errorf("axes %s: %s", f.ID, fmt.Sprintf(format, a...))
	}
	l := tc.lang
	src, err := os.ReadFile(filepath.Join(Dir(root, lang), "fixtures", f.ID, l.File))
	if err != nil {
		return nil, nil, err
	}
	wrapped, back, err := l.Wrap(src)
	if err != nil {
		return fail("wrap: %v", err)
	}
	bin, err := tc.build(root, f.ID, tmp, wrapped)
	if err != nil {
		return fail("%v", err)
	}
	obs, strs, log, err := l.FlowCalls(bin, truth.FlowSources)
	if err != nil {
		return fail("%v", err)
	}
	var rows []Row
	var prs []pairs.Row
	ran := map[string]bool{}
	for _, typ := range f.Types {
		for _, isFlow := range []bool{true, false} {
			fn := CtrlFunc(typ)
			if isFlow {
				fn = FlowFunc(typ)
			}
			ran[fn] = true
			if msg := checkRun(fn, isFlow, typ, obs, strs); msg != "" {
				return fail("%s", msg)
			}
			from, to, err := variantEnds(tc, f.Variant, src, fn, log[fn])
			if err != nil {
				return fail("%v", err)
			}
			r := Row{Fixture: f.ID, Flow: isFlow, Func: fn, ID: RowID(typ, isFlow), Sink: to, Source: from, Type: typ, Axis: f.Axis, Variant: f.Variant.Name, Pair: PairID(f.ID, typ)}
			rows = append(rows, r)
			prs = append(prs, pairs.Row{ID: r.ID, Pair: pairs.Pair{Source: from, Sink: to}, Flow: isFlow})
		}
	}
	if err := pairs.Check(prs); err != nil {
		return fail("%v", err)
	}
	for fn := range obs {
		if !ran[fn] {
			return fail("the driver ran %s, which is not a function of a pair", fn)
		}
	}
	var lines []string
	for _, r := range rows {
		b, err := truth.Canon(r)
		if err != nil {
			return fail("%v", err)
		}
		lines = append(lines, string(b))
	}
	sort.Strings(lines)
	calls, err = takeCalls(l, f.ID, f.Variant.ImplicitCalls, src, back, log)
	if err != nil {
		return fail("%v", err)
	}
	return []byte(strings.Join(lines, "")), calls, nil
}

// checkRun is the flow check of one function of a pair by the run (docs/SPEC.md §4): "" when it holds, else the message. A flow's sink
// changes with the source's value; a control's is called and does not.
func checkRun(fn string, flow bool, typ string, obs truth.FlowObs, strs truth.FlowStrObs) string {
	per, ok := obs[fn]
	if !ok || len(per) != len(truth.FlowSources) {
		return fmt.Sprintf("%s was not run with %d source values", fn, len(truth.FlowSources))
	}
	called, changed := false, false
	if typ == "string" {
		sp := strs[fn]
		if sp == nil {
			sp = make([][][]string, len(truth.FlowSources))
		}
		for _, runs := range sp {
			for _, t := range runs {
				called = called || len(t) > 0
			}
		}
		changed = truth.ChangesString(sp)
	} else {
		for _, runs := range per {
			for _, t := range runs {
				called = called || len(t) > 0
			}
		}
		changed = truth.Changes(per)
	}
	switch {
	case !flow && !called:
		return fmt.Sprintf("%s is a control but its sink is never called, so it tests nothing", fn)
	case flow && !changed:
		return fmt.Sprintf("%s is a flow but the sink's value never changes with the source's", fn)
	case !flow && changed:
		return fmt.Sprintf("%s is a control but the sink's value changes with the source's", fn)
	}
	return ""
}

// goEnds returns the positions ("fixture.go:line:col" of the name) of the one source call and the one sink call of the function fn.
func goEnds(src []byte, fn string) (source, sink string, err error) {
	srcs, sinks, err := goCalls(src, fn)
	if err != nil {
		return "", "", err
	}
	return one(fn, srcs, sinks)
}

var goSinkRE = regexp.MustCompile(`\b(?:sink|sinkString)\(`)

// one is the one source call and the one sink call of fn, or the error that says how many there are.
func one(fn string, srcs, sinks []string) (source, sink string, err error) {
	if len(srcs) != 1 || len(sinks) != 1 {
		return "", "", fmt.Errorf("%s has %d source calls and %d sink calls, not one each", fn, len(srcs), len(sinks))
	}
	return srcs[0], sinks[0], nil
}

// goCalls returns the positions of every source call and every sink call in the body of the function fn.
func goCalls(src []byte, fn string) (srcs, sinks []string, err error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "fixture.go", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, nil, err
	}
	var decl *ast.FuncDecl
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == fn {
			decl = fd
		}
	}
	if decl == nil {
		return nil, nil, fmt.Errorf("no function %s", fn)
	}
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		id, ok := c.Fun.(*ast.Ident)
		if !ok {
			return true
		}
		p := fset.Position(id.Pos())
		at := fmt.Sprintf("fixture.go:%d:%d", p.Line, p.Column)
		switch id.Name {
		case "source", "sourceString":
			srcs = append(srcs, at)
		case "sink", "sinkString":
			sinks = append(sinks, at)
		}
		return true
	})
	return srcs, sinks, nil
}

// takeCalls resolves the calls the runs of the pair functions saw, over all of them: one line for each (site, callee).
func takeCalls(l truth.Lang, id string, kinds []string, src []byte, back *wrap.Map, log map[string][]rt.Call) ([]byte, error) {
	var union []truth.Edge
	seen := map[truth.Edge]bool{}
	for _, fn := range sortedKeys(log) {
		if err := truth.MapBack([]rt.Run{{Calls: log[fn]}}, back); err != nil { // the columns of the wrapped copy back to the committed file
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		for _, c := range log[fn] {
			if c.File == "" && !c.Init { // the driver's call of the function (for Go, truth.CheckDriverCalls has made sure of it)
				continue
			}
			// A variant that lists no kind has explicit calls only. One that lists kinds hands the call, with what makes it implicit, to the
			// resolver, which fails on a call that no listed kind claims.
			implicit := c.Via != "" || c.Stmt != 0 || c.Init || c.Ctor != ""
			if c.File != l.File || implicit && len(kinds) == 0 {
				return nil, fmt.Errorf("%s: the call of %s (file %q, via %q) is not an explicit call of the fixture", fn, c.Callee, c.File, c.Via)
			}
			e := truth.Edge{Line: c.Line, Col: c.Col, Callee: c.Callee, Via: c.Via, ViaEntry: c.ViaEntry, Stmt: c.Stmt, Ctor: c.Ctor, Init: c.Init}
			if !seen[e] {
				seen[e] = true
				union = append(union, e)
			}
		}
	}
	res, err := l.Resolve(src, kinds, union)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, r := range res {
		m := map[string]any{"callee": r.Callee, "fixture": id, "implicit": r.Implicit, "site": fmt.Sprintf("%s:%d:%d", l.File, r.Line, r.Col)}
		if r.Implicit { // Resolve has checked that a listed kind claims it
			m["kind"] = r.Kind
		}
		if r.Kind == "defer" { // the statement that deferred the call (docs/SPEC.md §2.2)
			m["stmt"] = fmt.Sprintf("%s:%d:%d", l.File, r.Stmt, r.StmtCol)
		}
		b, err := truth.Canon(m)
		if err != nil {
			return nil, err
		}
		lines = append(lines, string(b))
	}
	sort.Strings(lines)
	return []byte(strings.Join(lines, "")), nil
}

// goBuild builds the fixture with its fixture.go replaced by the wrapped copy (go build -overlay), like the other sets do. A fixture
// that is a module of its own is built in its directory, with the committed module cache (gomod.go).
func goBuild(root, id, tmp string, wrapped []byte) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(tmp, id+".src")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	copyPath := filepath.Join(dir, "fixture.go")
	if err := os.WriteFile(copyPath, wrapped, 0o644); err != nil {
		return "", err
	}
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": {filepath.Join(abs, "axes", "go", "fixtures", id, "fixture.go"): copyPath}})
	if err != nil {
		return "", err
	}
	overlayPath := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0o644); err != nil {
		return "", err
	}
	bin := filepath.Join(tmp, id)
	cmd := exec.Command("go", "build", "-buildvcs=false", "-gcflags=all=-l", "-overlay", overlayPath, "-o", bin, "./axes/go/fixtures/"+id)
	cmd.Dir = root
	if axis, _, _ := strings.Cut(id, "--"); goOwnModule(axis) {
		cmd = exec.Command("go", "build", "-buildvcs=false", "-mod=readonly", "-gcflags=all=-l", "-overlay", overlayPath, "-o", bin, ".")
		cmd.Dir, cmd.Env = filepath.Join(abs, "axes", "go", "fixtures", id), goModuleEnv(abs)
	}
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, b)
	}
	return bin, nil
}

// CheckRun is the flow check of one function of a pair by the run, for a set that takes its pairs the way this one does (G29).
func CheckRun(fn string, flow bool, typ string, obs truth.FlowObs, strs truth.FlowStrObs) string {
	return checkRun(fn, flow, typ, obs, strs)
}

// Ends returns the positions of the one source call and the one sink call of the function fn of a fixture file of lang that this
// generator wrote (a function that starts at a line of its own and ends at the next `}` at the start of a line).
func Ends(lang string, src []byte, fn string) (source, sink string, err error) {
	return toolchains[lang].ends(src, fn)
}
