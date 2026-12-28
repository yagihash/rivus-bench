package codegen

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/pairs"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/truth"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// The take of the codegen set. Like the axes set it is a package of its own: harness/truth (whose Go files the Rust shared input hash
// covers) is used and not changed. For each fixture codegen/<lang>/fixtures/<shape>--<mechanism> the take
//  1. wraps the hand-written file and the other source files of the fixture (the generated ones), builds them with the end-recording
//     wrapper and runs every pair function once for each source value (truth.FlowSources);
//  2. checks each pair by that run: the sink of the flow function changes with the source, and the sink of its control does not and is
//     called. A pair that fails is an error of the table, not truth;
//  3. reads the position of the source and of the sink of each function from the hand-written file, and the position of the generated code
//     (`gen`) by searching the variant's Mark in its file; the position-pair rule (package pairs) holds for the (source, sink) of the rows;
//  4. resolves the calls the runs saw, in the file of their site (the generated file has calls too). A variant lists the kinds of implicit
//     call it makes (Variant.ImplicitCalls): a listed kind that is not observed is allowed, and an implicit call that no listed kind
//     claims fails the take.
//
// A callee that a Rust derive generates has a calls row too: the derive writes its own probe into the code it emits (the position of the
// derive's name in the hand-written file, from Span::call_site, see pmHelpers), so the function is a callee at the place the derive stands.
// The files are codegen/<lang>/truth/<id>.flow.jsonl and <id>.calls.jsonl; the toolchain is recorded in codegen/<lang>/_meta.json.

// toolchain is what the take needs of a language besides harness/truth's Lang: the build of a wrapped fixture, which source files it
// has besides the hand-written one, and the build.
type toolchain struct {
	lang   truth.Lang
	build  func(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error)
	extras func(dir string) ([]string, error) // the source files that are wrapped with the hand-written one
}

var toolchains = map[string]toolchain{
	"go":   {truth.GoLang, goBuild, truth.GoLang.Extras},
	"dart": {truth.DartLang, dartBuild, truth.DartLang.Extras},
	"rust": {truth.RustLang, rustBuild, nil},
}

// Row is a flow row of the truth as the take writes it.
type Row struct {
	Fixture   string `json:"fixture"`
	Flow      bool   `json:"flow"`
	Func      string `json:"func"`
	Gen       string `json:"gen"`
	ID        string `json:"id"`
	Implicit  bool   `json:"implicit"`
	Key       string `json:"key,omitempty"`
	Mechanism string `json:"mechanism"`
	Pair      string `json:"pair"`
	Shape     string `json:"shape"`
	Sink      string `json:"sink"`
	Source    string `json:"source"`
	Type      string `json:"type"`
}

// Take takes the truth of the fixtures of codegen/<lang>/fixtures that match one of the globs only (all when it is empty); the files of the
// others are copied from the committed truth, so that the result is the whole directory.
func Take(root, lang string, only []string) (map[string][]byte, error) {
	tc, ok := toolchains[lang]
	if !ok {
		return nil, fmt.Errorf("codegen: no take for -lang %s", lang)
	}
	tables, err := Load(TablesDir(root, lang))
	if err != nil {
		return nil, err
	}
	fixtures := Fixtures(lang, tables)
	tmp, err := os.MkdirTemp("", "take-codegen-")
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
		return nil, errors.New(strings.Join(msgs, "\n"))
	}
	if lang == "dart" { // a constructor without a body has no probe: its calls are derived from the source (SPEC §2.2), as the axes set does
		derived, err := axes.DartDerivedCalls(root, filepath.Join("codegen", "dart", "fixtures"))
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
		b, err := os.ReadFile(filepath.Join(TruthDir(root, lang), id+ext))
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

// srcFiles are the source files that a take wraps: the hand-written file (by l.File) and the others of its language.
type srcFiles struct {
	srcs  map[string][]byte    // the committed text, by path below the fixture
	extra map[string][]byte    // the wrapped copies of the files besides the hand-written one
	back  map[string]*wrap.Map // the way back for the positions of each file
	crate map[string][]byte    // the files of the fixture's own crates (`pm/`), not wrapped: the resolver reads what a derive writes
}

func takeFixture(tc toolchain, root, lang string, f Fixture, tmp string) (flow, calls []byte, err error) {
	fail := func(format string, a ...any) ([]byte, []byte, error) {
		return nil, nil, fmt.Errorf("codegen %s: %s", f.ID, fmt.Sprintf(format, a...))
	}
	l := tc.lang
	dir := filepath.Join(Dir(root, lang), "fixtures", f.ID)
	src, err := os.ReadFile(filepath.Join(dir, l.File))
	if err != nil {
		return nil, nil, err
	}
	wrapped, back, err := l.Wrap(src)
	if err != nil {
		return fail("wrap: %v", err)
	}
	sf := srcFiles{map[string][]byte{l.File: src}, map[string][]byte{}, map[string]*wrap.Map{l.File: back}, map[string][]byte{}}
	// Only the top level of pm/src is read: a crate of a fixture has its files there, not in a subdirectory.
	ents, err := os.ReadDir(filepath.Join(dir, "pm", "src"))
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, err
	}
	for _, en := range ents {
		b, err := os.ReadFile(filepath.Join(dir, "pm", "src", en.Name()))
		if err != nil {
			return nil, nil, err
		}
		sf.crate["pm/src/"+en.Name()] = b
	}
	if tc.extras != nil {
		names, err := tc.extras(dir)
		if err != nil {
			return fail("%v", err)
		}
		for _, n := range names {
			b, err := os.ReadFile(filepath.Join(dir, n))
			if err != nil {
				return nil, nil, err
			}
			if sf.extra[n], sf.back[n], err = l.Wrap(b); err != nil {
				return fail("wrap %s: %v", n, err)
			}
			sf.srcs[n] = b
		}
	}
	bin, err := tc.build(root, f.ID, tmp, wrapped, sf.extra)
	if err != nil {
		return fail("%v", err)
	}
	obs, strs, log, err := l.FlowCalls(bin, truth.FlowSources)
	if err != nil {
		return fail("%v", err)
	}
	var rows []Row
	var prs []pairs.Row
	want := map[string]bool{}
	for _, u := range Units(f.Shape) {
		s, _ := axes.SlotsOf(lang, u.Type)
		for _, isFlow := range []bool{true, false} {
			fn := CtrlFunc(u)
			if isFlow {
				fn = FlowFunc(u)
			}
			want[fn] = true
			if msg := axes.CheckRun(fn, isFlow, u.Type, obs, strs); msg != "" {
				return fail("%s", msg)
			}
			from, to, err := axes.Ends(lang, src, fn)
			if err != nil {
				return fail("%v", err)
			}
			gen, err := genPos(dir, l.File, src, f.Variant, s, u)
			if err != nil {
				return fail("%v", err)
			}
			r := Row{Fixture: f.ID, Flow: isFlow, Func: fn, Gen: gen, ID: RowID(u, isFlow), Key: u.Key, Mechanism: f.Variant.Name, Pair: PairID(f.ID, u), Shape: f.Shape, Sink: to, Source: from, Type: u.Type}
			rows = append(rows, r)
			prs = append(prs, pairs.Row{ID: r.ID, Pair: pairs.Pair{Source: from, Sink: to}, Flow: isFlow})
		}
	}
	if err := checkDistinctGen(rows); err != nil {
		return fail("%v", err)
	}
	if err := pairs.Check(prs); err != nil {
		return fail("%v", err)
	}
	for fn := range obs {
		if !want[fn] {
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
	calls, err = takeCalls(l, f, sf, log)
	if err != nil {
		return fail("%v", err)
	}
	return []byte(strings.Join(lines, "")), calls, nil
}

// checkDistinctGen fails when two types have the same gen: the generated code of two types is in two places, so a mark that cannot tell
// them apart is wrong.
func checkDistinctGen(rows []Row) error {
	byType := map[string]string{}
	for _, r := range rows {
		for t, g := range byType {
			if t != r.Type && g == r.Gen {
				return fmt.Errorf("the types %s and %s have the same gen %s: the mark needs a slot, or a mark_after", t, r.Type, g)
			}
		}
		byType[r.Type] = r.Gen
	}
	return nil
}

// genPos is the position (file:line:col, the column being the 1-based byte column) of the first place in the file of the variant's Mark
// where the text of the mark (with the slots of the unit filled) is.
func genPos(dir, mainFile string, mainSrc []byte, v Variant, s axes.TypeSlots, u Unit) (string, error) {
	file, text := mainFile, mainSrc
	if v.MarkFile != "" {
		b, err := os.ReadFile(filepath.Join(dir, v.MarkFile))
		if err != nil {
			return "", err
		}
		file, text = v.MarkFile, b
	}
	return markPos(file, text, v, s, u)
}

// markPos is the position (file:line:col) of the variant's Mark (and MarkAfter) for a unit in the text of file.
func markPos(file string, text []byte, v Variant, s axes.TypeSlots, u Unit) (string, error) {
	mark := fill([]string{v.Mark}, s, u)[0]
	from := 0
	if v.MarkAfter != "" {
		after := fill([]string{v.MarkAfter}, s, u)[0]
		if from = bytes.Index(text, []byte(after)); from < 0 {
			return "", fmt.Errorf("mark_after %q is not in %s", after, file)
		}
	}
	i := bytes.Index(text[from:], []byte(mark))
	if i < 0 {
		return "", fmt.Errorf("the mark %q is not in %s", mark, file)
	}
	i += from
	line := 1 + bytes.Count(text[:i], []byte("\n"))
	col := i - bytes.LastIndexByte(text[:i], '\n')
	return fmt.Sprintf("%s:%d:%d", file, line, col), nil
}

// takeCalls resolves the calls the runs of the pair functions saw, over all of them: one line for each (site, callee). The sites of the
// generated files are positions in them.
func takeCalls(l truth.Lang, f Fixture, sf srcFiles, log map[string][]rt.Call) ([]byte, error) {
	var union []truth.Edge
	seen := map[truth.Edge]bool{}
	for _, fn := range sortedKeys(log) {
		byFile := map[string][]rt.Call{}
		for _, c := range log[fn] {
			if c.File == "" && !c.Init { // the driver's call of the function (for Go, truth.CheckDriverCalls has made sure of it)
				continue
			}
			if c.File == l.File {
				c.File = ""
			}
			if c.File != "" && sf.srcs[c.File] == nil {
				return nil, fmt.Errorf("%s: a call from %s, which is not a file of the fixture", fn, c.File)
			}
			byFile[c.File] = append(byFile[c.File], c)
		}
		for _, file := range sortedKeys(byFile) {
			key := file
			if key == "" {
				key = l.File
			}
			if err := truth.MapBack([]rt.Run{{Calls: byFile[file]}}, sf.back[key]); err != nil { // the columns of the wrapped copy back to the committed file
				return nil, fmt.Errorf("%s: %w", fn, err)
			}
			for _, c := range byFile[file] {
				e := truth.Edge{File: file, Line: c.Line, Col: c.Col, Callee: c.Callee, Via: c.Via, Stmt: c.Stmt, Ctor: c.Ctor, Init: c.Init}
				if !seen[e] {
					seen[e] = true
					union = append(union, e)
				}
			}
		}
	}
	var res []truth.Resolved
	var err error
	if l.ResolveFiles != nil {
		all := maps.Clone(sf.srcs)
		maps.Copy(all, sf.crate)
		res, err = l.ResolveFiles(all, l.File, f.Variant.ImplicitCalls, union)
	} else {
		res, err = l.Resolve(sf.srcs[l.File], f.Variant.ImplicitCalls, union)
	}
	if ne := (*truth.NotObservedError)(nil); errors.As(err, &ne) {
		err = nil // a listed kind may go unobserved; an implicit call that no kind claims still fails
	}
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, r := range res {
		file := l.File
		if r.File != "" {
			file = r.File
		}
		m := map[string]any{"callee": r.Callee, "fixture": f.ID, "implicit": r.Implicit, "site": fmt.Sprintf("%s:%d:%d", file, r.Line, r.Col)}
		if r.Kind != "" {
			m["kind"] = r.Kind
		}
		if r.Stmt != 0 {
			m["stmt"] = fmt.Sprintf("%s:%d:%d", file, r.Stmt, r.StmtCol)
		}
		if r.Via != "" {
			m["via"] = r.Via
			if r.ViaEntry != "" {
				m["via_entry"] = r.ViaEntry
			}
			if r.ViaSyntax != "" {
				m["via_syntax"] = r.ViaSyntax
			}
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
