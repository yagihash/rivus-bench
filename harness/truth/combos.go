package truth

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// The combos set: the fixtures of combos/<lang>/fixtures/<id>/ are taken like fixtures, except that the
// calls truth is the union of the calls the probes saw in the flow runs of every variant, and a flow row has the fields ctx, combo
// and hops. Go, Dart and Rust (a Dart or Rust combo fixture may have other files and libraries: Lang.Extras).

// ComboFile is the generator's record of a combo fixture (in its directory): the variants it wrote, and the position of every marker
// of their hops. The take reads positions from it and types none.
const ComboFile = "combo.json"

// Hop is one edge between the source and the sink of a combo variant (plan §3.2); Callee is on a call edge only.
type Hop struct {
	Edge   string `json:"edge"`
	Site   string `json:"site"`
	Callee string `json:"callee,omitempty"`
}

// ComboVariant is one variant function of a combo fixture: Base is the id of the base row's flow or control it is a copy of.
type ComboVariant struct {
	Func string `json:"func"`
	Base string `json:"base"`
	Ctx  string `json:"ctx"`
	Sink string `json:"sink"` // the position of the sink call in the body (the body is not in the variant: plan §2.1)
	Hops []Hop  `json:"hops"`
}

// hopsWithCall are the hops that are a call: their (site, callee) must be a line of the calls truth.
var hopsWithCall = map[string]bool{"arg-param": true, "dispatch": true, "closure-call": true, "return-result": true}

// retHops is the order of the hops of a return-direction variant, by context.
var retHops = map[string][]string{
	"call": {"arg-param", "return-result"}, "file": {"arg-param", "return-result"}, "pkg": {"arg-param", "return-result"},
	"generic": {"arg-param", "generic-bind", "return-result"}, "closure": {"capture", "closure-call", "return-result"},
	"iface": {"arg-param", "dispatch", "return-result"}, "field": {"arg-param", "field-store", "field-load"},
	"elem": {"arg-param", "elem-store", "elem-load"}, "ref": {"arg-param", "ref-store", "ref-load"},
	// G18, the async contexts: the awaited result, the value of the `then` chain, the value a listener or an `await for` receives
	"await": {"arg-param", "return-result"}, "then": {"then-callback", "return-result"},
	"listen": {"arg-param", "return-result", "stream-add", "stream-event"}, "listen-async": {"arg-param", "return-result", "stream-add", "stream-event"}, "awaitfor": {"stream-add", "stream-event"},
	// Go: the one-shot result chan, and the shared variable read after Wait (both come back at the `go` statement); an unbuffered chan
	"go": {"arg-param", "return-result"}, "wg": {"arg-param", "return-result"}, "chan": {"arg-param", "chan-send", "chan-recv"},
	// Rust: the closure that std runs (two for scope) and the call in it, whose result `join` hands back; a value sent over a channel
	"thread": {"capture", "arg-param", "return-result"}, "scope": {"capture", "capture", "arg-param", "return-result"},
	"mpsc": {"capture", "arg-param", "chan-send", "chan-recv"},
	// G22, the dyn contexts: the dynamic call is the arg-param hop, and its result the return-result one
	"reflect-call": {"arg-param", "return-result"}, "reflect-method": {"arg-param", "return-result"}, "reflect-index": {"arg-param", "return-result"},
	"dynamic-call": {"arg-param", "return-result"}, "dynamic-fn": {"arg-param", "return-result"}, "fn-apply": {"arg-param", "return-result"},
	"any-downcast": {"arg-param", "return-result"}, "any-method": {"arg-param", "return-result"},
	// G23, the static dispatch contexts of Rust: the call through the bound or `impl Trait` comes after the call of the function; bound-dyn is the control
	"bound": {"arg-param", "static-dispatch", "return-result"}, "impl-arg": {"arg-param", "static-dispatch", "return-result"},
	"impl-ret": {"arg-param", "static-dispatch", "return-result"}, "bound-dyn": {"arg-param", "dispatch", "return-result"},
	"mixin": {"arg-param", "return-result"}, // G23, Dart: the method of the mixin is called on an instance of a class that applies it
}

// RetDir is the field dir of every row of the return direction; a row without dir is the argument direction.
const RetDir = "ret"

// ComboLang is the language l for the fixtures of combos/<lang>/fixtures.
func ComboLang(l Lang) (Lang, error) {
	if l.FlowCalls == nil || (l.Name != "go" && l.Name != "dart" && l.Name != "rust") {
		return l, fmt.Errorf("the combos set is for -lang go, dart and rust only so far")
	}
	if l.Name != "go" {
		return l, nil
	}
	l.Build = func(root, id, tmp string, wrapped []byte) (string, error) {
		return goBuildIn(filepath.Join("combos", l.Name, "fixtures"), root, id, tmp, wrapped)
	}
	return l, nil
}

// ComboRetLang is ComboLang for the fixtures of combos/<lang>/return/fixtures.
func ComboRetLang(l Lang) (Lang, error) {
	l, err := ComboLang(l)
	if err != nil {
		return l, err
	}
	in := filepath.Join("combos", l.Name, "return", "fixtures")
	l.BuildExtra = func(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
		switch l.Name {
		case "go":
			return goBuildIn(in, root, id, tmp, wrapped)
		case "dart":
			return dartBuildIn(in, root, id, tmp, wrapped, extra)
		}
		return rustBuildIn(in, root, id, tmp, wrapped, extra)
	}
	return l, nil
}

// ComboDir is combos/<lang>/truth, where the truth of the set is.
func ComboDir(root, lang string) string { return filepath.Join(root, "combos", lang, "truth") }

// ComboRetDir is combos/<lang>/return/truth.
func ComboRetDir(root, lang string) string {
	return filepath.Join(root, "combos", lang, "return", "truth")
}

// The trees under combos/<lang>/ besides the base one: the sets "return" (G14), "xmod" (G17), "async" (G18), "dyn" (G22) and "nest" (G23).
const (
	setReturn = "return"
	setXmod   = "xmod"
	setAsync  = "async"
	setDyn    = "dyn"
	setNest   = "nest"
	setTry    = "try"
)

// twoDir tells whether the set holds both directions in one tree (<id> and <id>--ret): the async, the dyn and the nest ones.
func twoDir(set string) bool {
	return set == setAsync || set == setDyn || set == setNest || set == setTry
}

// treeCtxs are the contexts of the trees that hold both directions, by set; the rows of a tree have one of its contexts.
var treeCtxs = map[string]map[string]bool{
	setAsync: asyncCtxs,
	setNest:  nestCtxs,
	setTry:   tryCtxs,
	setDyn: {"reflect-call": true, "reflect-method": true, "reflect-index": true, "dynamic-call": true, "dynamic-fn": true, "fn-apply": true,
		"any-downcast": true, "any-method": true},
}

// asyncCtxs are the contexts of the async tree (G18); harness/combos is not imported here, a test keeps the list equal to its own.
var asyncCtxs = map[string]bool{"await": true, "then": true, "listen": true, "listen-async": true, "awaitfor": true, "go": true, "chan": true, "wg": true,
	"thread": true, "mpsc": true, "scope": true}

// tryCtxs are the contexts of the try tree (TRY-a); harness/combos is not imported here, a test keeps the list equal to its own (tryOwn).
var tryCtxs = map[string]bool{"try-rethrow": true, "try-rethrow-q": true, "try-swallow": true, "try-return": true, "try-finally": true}

// nestCtxs are the contexts of the nest tree (G23): the ordered pairs <outer>+<inner> of sync contexts, 12 of distinct contexts among
// call, generic, iface and closure, 8 of field and ref stacked with closure and iface in both orders, and 3 of one context twice.
// harness/combos is not imported here; a test keeps the list equal to its own (NestPairs).
var nestCtxs = map[string]bool{
	"call+generic": true, "call+iface": true, "call+closure": true, "generic+call": true, "generic+iface": true, "generic+closure": true,
	"iface+call": true, "iface+generic": true, "iface+closure": true, "closure+call": true, "closure+generic": true, "closure+iface": true,
	"field+closure": true, "closure+field": true, "field+iface": true, "iface+field": true,
	"ref+closure": true, "closure+ref": true, "ref+iface": true, "iface+ref": true,
	"closure+closure": true, "iface+iface": true, "generic+generic": true,
}

// comboBase is the root of a set: combos/<lang> (set ""), combos/<lang>/return or combos/<lang>/xmod.
func comboBase(lang, set string) string { return filepath.Join("combos", lang, set) }

// ComboXmodLang is ComboLang for the fixtures of combos/<lang>/xmod/fixtures (G17). A fixture there has two modules, so the build is
// each language's own; a language whose build is not written yet fails when a fixture is taken (an empty tree takes nothing).
func ComboXmodLang(l Lang) (Lang, error) {
	l, err := ComboLang(l)
	if err != nil {
		return l, err
	}
	name := l.Name
	if name == "dart" {
		l.File, l.Extras, l.BuildExtra = "app/fixture.dart", dartXmodExtras, dartXmodBuild
		return l, nil
	}
	l.Build = func(string, string, string, []byte) (string, error) {
		return "", fmt.Errorf("combos/%s/xmod: the build of a two-module fixture is not written yet", name)
	}
	l.BuildExtra = func(string, string, string, []byte, map[string][]byte) (string, error) {
		return "", fmt.Errorf("combos/%s/xmod: the build of a two-module fixture is not written yet", name)
	}
	if name == "go" {
		l = goXmodLang(l)
	}
	if name == "rust" {
		rustXmodLang(&l)
	}
	return l, nil
}

// ComboXmodDir is combos/<lang>/xmod/truth.
func ComboXmodDir(root, lang string) string {
	return filepath.Join(root, comboBase(lang, setXmod), "truth")
}

// TakeCombosXmod is TakeCombos for the fixtures of combos/<lang>/xmod/fixtures: rows of the contexts xmod and xwork, with no dir. The
// tree may not exist yet, or be empty: nothing is taken then.
func TakeCombosXmod(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	if ents, err := os.ReadDir(filepath.Join(root, comboBase(l.Name, setXmod), "fixtures")); err != nil && !os.IsNotExist(err) {
		return nil, err
	} else if len(ents) == 0 {
		return map[string][]byte{}, nil
	}
	return takeComboSet(root, l, opt, setXmod)
}

// WriteCombosXmod writes the files of TakeCombosXmod to combos/<lang>/xmod/truth.
func WriteCombosXmod(root, lang string, files map[string][]byte) error {
	if _, err := os.Stat(filepath.Join(root, comboBase(lang, setXmod))); os.IsNotExist(err) {
		return nil // no tree, no files: taking never creates the tree
	}
	return writeDir(ComboXmodDir(root, lang), files)
}

// CheckComboXmodFiles is CheckComboFiles for combos/<lang>/xmod/truth: every row has the ctx xmod or xwork.
// A language with no tree yet has nothing to check.
func CheckComboXmodFiles(root, lang string) []string {
	if _, err := os.Stat(filepath.Join(root, comboBase(lang, setXmod))); os.IsNotExist(err) {
		return nil
	}
	return checkComboFiles(root, lang, setXmod)
}

// ComboAsyncLang is ComboLang for the fixtures of combos/<lang>/async/fixtures (G18). The build of an async fixture is not written yet:
// an empty tree takes nothing, and a fixture fails with that reason.
func ComboAsyncLang(l Lang) (Lang, error) { return comboTreeLang(l, setAsync) }

// ComboDynLang is ComboLang for the fixtures of combos/<lang>/dyn/fixtures (G22), built like the async ones.
func ComboDynLang(l Lang) (Lang, error) { return comboTreeLang(l, setDyn) }

// ComboNestLang is ComboLang for the fixtures of combos/<lang>/nest/fixtures (G23), built like the async ones.
func ComboNestLang(l Lang) (Lang, error) { return comboTreeLang(l, setNest) }

// ComboTryLang is ComboLang for the fixtures of combos/<lang>/try/fixtures (TRY-a), built like the async ones.
func ComboTryLang(l Lang) (Lang, error) { return comboTreeLang(l, setTry) }

func comboTreeLang(l Lang, tree string) (Lang, error) {
	l, err := ComboLang(l)
	if err != nil {
		return l, err
	}
	if l.Name == "dart" {
		in := filepath.Join("combos", "dart", tree, "fixtures") // one package, built as a base fixture is, from its own tree (<id> and <id>--ret)
		l.BuildExtra = func(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
			return dartBuildIn(in, root, id, tmp, wrapped, extra)
		}
		return l, nil
	}
	if l.Name == "go" {
		in := filepath.Join("combos", "go", tree, "fixtures") // one package, built as a base fixture is, from its own tree
		l.Build = func(root, id, tmp string, wrapped []byte) (string, error) {
			return goBuildIn(in, root, id, tmp, wrapped)
		}
		l.BuildExtra = nil
		return l, nil
	}
	if l.Name == "rust" {
		in := filepath.Join("combos", "rust", tree, "fixtures") // one crate, built as a base fixture is, from its own tree
		l.BuildExtra = func(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
			return rustBuildIn(in, root, id, tmp, wrapped, extra)
		}
		return l, nil
	}
	err = fmt.Errorf("combos/%s/%s: the build of a fixture is not written yet", l.Name, tree)
	l.Build = func(string, string, string, []byte) (string, error) { return "", err }
	l.BuildExtra = func(string, string, string, []byte, map[string][]byte) (string, error) { return "", err }
	return l, nil
}

// TakeCombosAsync is TakeCombos for the fixtures of combos/<lang>/async/fixtures: rows of the async contexts, in the argument direction
// (no dir) and the return direction (dir "ret"). The tree may not exist yet, or be empty: nothing is taken then.
func TakeCombosAsync(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	return takeCombosTree(root, l, opt, setAsync)
}

// TakeCombosDyn is TakeCombos for the fixtures of combos/<lang>/dyn/fixtures (G22), in both directions like the async set.
func TakeCombosDyn(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	return takeCombosTree(root, l, opt, setDyn)
}

// TakeCombosNest is TakeCombos for the fixtures of combos/<lang>/nest/fixtures (G23), in both directions like the async set.
func TakeCombosNest(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	return takeCombosTree(root, l, opt, setNest)
}

// TakeCombosTry is TakeCombos for the fixtures of combos/<lang>/try/fixtures (TRY-a), in the argument direction.
func TakeCombosTry(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	return takeCombosTree(root, l, opt, setTry)
}

func takeCombosTree(root string, l Lang, opt TakeOptions, set string) (map[string][]byte, error) {
	if ents, err := os.ReadDir(filepath.Join(root, comboBase(l.Name, set), "fixtures")); err != nil && !os.IsNotExist(err) {
		return nil, err
	} else if len(ents) == 0 {
		return map[string][]byte{}, nil
	}
	return takeComboSet(root, l, opt, set)
}

// WriteCombosAsync writes the files of TakeCombosAsync to combos/<lang>/async/truth; with no tree it writes nothing.
func WriteCombosAsync(root, lang string, files map[string][]byte) error {
	return writeCombosTree(root, lang, setAsync, files)
}

// WriteCombosDyn writes the files of TakeCombosDyn to combos/<lang>/dyn/truth; with no tree it writes nothing.
func WriteCombosDyn(root, lang string, files map[string][]byte) error {
	return writeCombosTree(root, lang, setDyn, files)
}

// WriteCombosNest writes the files of TakeCombosNest to combos/<lang>/nest/truth; with no tree it writes nothing.
func WriteCombosNest(root, lang string, files map[string][]byte) error {
	return writeCombosTree(root, lang, setNest, files)
}

// WriteCombosTry writes the files of TakeCombosTry to combos/<lang>/try/truth; with no tree it writes nothing.
func WriteCombosTry(root, lang string, files map[string][]byte) error {
	return writeCombosTree(root, lang, setTry, files)
}

func writeCombosTree(root, lang, set string, files map[string][]byte) error {
	if _, err := os.Stat(filepath.Join(root, comboBase(lang, set))); os.IsNotExist(err) {
		return nil
	}
	return writeDir(filepath.Join(root, comboBase(lang, set), "truth"), files)
}

// CheckComboAsyncFiles is CheckComboFiles for combos/<lang>/async/truth: every row has an async ctx, and a row with dir "ret" has the
// combo string ending in ":ret". A language with no tree yet has nothing to check.
func CheckComboAsyncFiles(root, lang string) []string { return checkComboTree(root, lang, setAsync) }

// CheckComboDynFiles is CheckComboAsyncFiles for combos/<lang>/dyn/truth: every row has a dyn ctx.
func CheckComboDynFiles(root, lang string) []string { return checkComboTree(root, lang, setDyn) }

// CheckComboNestFiles is CheckComboAsyncFiles for combos/<lang>/nest/truth: every row has a nest ctx (<outer>+<inner>).
func CheckComboNestFiles(root, lang string) []string { return checkComboTree(root, lang, setNest) }

// CheckComboTryFiles is CheckComboAsyncFiles for combos/<lang>/try/truth: every row has a try ctx.
func CheckComboTryFiles(root, lang string) []string { return checkComboTree(root, lang, setTry) }

func checkComboTree(root, lang, set string) []string {
	if _, err := os.Stat(filepath.Join(root, comboBase(lang, set))); os.IsNotExist(err) {
		return nil
	}
	return checkComboFiles(root, lang, set)
}

// TakeCombosRet is TakeCombos for the return direction: the fixtures of combos/<lang>/return/fixtures, rows with dir "ret".
func TakeCombosRet(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	return takeComboSet(root, l, opt, setReturn)
}

// WriteCombosRet writes the files of TakeCombosRet to combos/<lang>/return/truth.
func WriteCombosRet(root, lang string, files map[string][]byte) error {
	return writeDir(ComboRetDir(root, lang), files)
}

// TakeCombos takes the truth of every fixture of combos/<l.Name>/fixtures (only the ones opt.Only selects; the other ones' files are
// kept as committed): <id>.flow.jsonl and <id>.calls.jsonl. l is the result of ComboLang. The meaning table and the row of <id> are
// those of the base fixture.
func TakeCombos(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	return takeComboSet(root, l, opt, "")
}

func takeComboSet(root string, l Lang, opt TakeOptions, set string) (map[string][]byte, error) {
	byID, meaning, _, err := loadFixtures(root, l)
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(filepath.Join(root, comboBase(l.Name, set), "fixtures"))
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range ents {
		// <id>--ret (G18) is taken with <id>
		n, isRet := strings.CutSuffix(e.Name(), retDir)
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && (isRet || !strings.Contains(n, "@")) && !slices.Contains(ids, n) { // <id>@xwork too
			ids = append(ids, n)
		}
	}
	sel := make([]bool, len(ids))
	for i := range sel {
		sel[i] = true
	}
	if len(opt.Only) > 0 {
		if sel, err = selectIDs(ids, opt.Only); err != nil {
			return nil, err
		}
	}
	tmp := ""
	if opt.Builds != nil {
		tmp = opt.Builds.dir
	} else {
		if tmp, err = os.MkdirTemp("", "take-combos-"); err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmp)
	}
	files := map[string][]byte{}
	errs := make([]error, len(ids))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// not asked for (-only), or the truth of another machine (the base row's `arch`: CI takes it, the files stay as committed)
			if !sel[i] || !byID[id].OnHost() {
				mu.Lock()
				defer mu.Unlock()
				errs[i] = keepCommittedIn(filepath.Join(root, comboBase(l.Name, set), "truth"), id, files)
				if opt.Stats != nil {
					opt.Stats.Left++
				}
				return
			}
			var flow, calls []byte
			var err error
			if _, serr := os.Stat(filepath.Join(root, comboBase(l.Name, set), "fixtures", id)); serr == nil || !twoDir(set) {
				flow, calls, err = takeCombo(root, l, id, byID[id], meaning[id], tmp, opt.Builds, set, "")
			}
			if _, serr := os.Stat(filepath.Join(root, comboBase(l.Name, set), "fixtures", id+retDir)); err == nil && serr == nil && twoDir(set) {
				// the return direction of an async fixture: its rows (dir "ret") follow those of the argument direction
				var rf, rc []byte
				if rf, rc, err = takeCombo(root, l, id, byID[id], meaning[id], tmp, opt.Builds, set, retDir); err == nil {
					flow, calls = append(flow, rf...), append(calls, rc...)
				}
			}
			if _, serr := os.Stat(filepath.Join(root, comboBase(l.Name, set), "fixtures", id+xworkDir)); err == nil && serr == nil {
				// the go.work form of the same fixture: its rows (ctx xwork) follow those of xmod
				var wf, wc []byte
				if wf, wc, err = takeCombo(root, l, id, byID[id], meaning[id], tmp, opt.Builds, set, xworkDir); err == nil {
					flow, calls = append(flow, wf...), append(calls, wc...)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			if opt.Stats != nil {
				opt.Stats.Taken++
			}
			files[id+".flow.jsonl"], files[id+".calls.jsonl"], errs[i] = flow, calls, err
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

// WriteCombos writes the files of TakeCombos to combos/<lang>/truth and removes the ones of a fixture that is gone.
func WriteCombos(root, lang string, files map[string][]byte) error {
	return writeDir(ComboDir(root, lang), files)
}

// xworkDir is the suffix of the directory of the go.work form of a fixture (G17): combos/go/xmod/fixtures/<id>@xwork.
const xworkDir = "@xwork"

// retDir is the suffix of the directory of the return direction of an async fixture (G18): combos/<lang>/async/fixtures/<id>--ret.
const retDir = "--ret"

// takeCombo takes the fixture in the directory <id><sub> (sub is "" or xworkDir) of the set.
func takeCombo(root string, l Lang, id string, row table.Row, m table.Meaning, tmp string, builds *Builds, set, sub string) (flow, calls []byte, err error) {
	fail := func(format string, a ...any) ([]byte, []byte, error) {
		return nil, nil, fmt.Errorf("combo %s: %s", id, fmt.Sprintf(format, a...))
	}
	if m.Row == "" {
		return fail("no meaning table for the base fixture")
	}
	if m.FreshProcess {
		return fail("a fresh_process row is not in the combos set yet")
	}
	ret := set == setReturn || sub == retDir
	dir := filepath.Join(root, comboBase(l.Name, set), "fixtures", id+sub)
	src, err := os.ReadFile(filepath.Join(dir, l.File))
	if err != nil {
		return nil, nil, err
	}
	var rec struct {
		Variants []ComboVariant `json:"variants"`
	}
	b, err := os.ReadFile(filepath.Join(dir, ComboFile))
	if err == nil {
		err = json.Unmarshal(b, &rec)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("combo %s: %s: %w", id, ComboFile, err)
	}
	wrapped, back, err := l.Wrap(src)
	if err != nil {
		return fail("wrap: %v", err)
	}
	// the other files of the fixture (a part file, a library of its own), wrapped as fixture.dart is, and their sources by path
	srcs, maps, extra := map[string][]byte{l.File: src}, map[string]*wrap.Map{l.File: back}, map[string][]byte{}
	if l.Extras != nil {
		names, err := l.Extras(dir)
		if err != nil {
			return fail("%v", err)
		}
		for _, n := range names {
			b, err := os.ReadFile(filepath.Join(dir, n))
			if err != nil {
				return nil, nil, err
			}
			if extra[n], maps[n], err = l.Wrap(b); err != nil {
				return fail("wrap %s: %v", n, err)
			}
			srcs[n] = b
		}
	}
	art, err := builds.build(id+sub, func() (string, error) {
		if l.BuildExtra != nil {
			return l.BuildExtra(root, id+sub, tmp, wrapped, extra)
		}
		return l.Build(root, id+sub, tmp, wrapped)
	})
	if err != nil {
		return fail("%v", err)
	}
	if cs := loopListeners(rec.Variants, l.File); l.AllowFromLoop != nil && len(cs) > 0 {
		l = l.AllowFromLoop(l, cs)
	}
	obs, strs, log, err := l.FlowCalls(art, FlowSources)
	if err == nil && twoDir(set) { // G18, G22: the async forms are deterministic by design; the take proves it
		err = checkRepeat(l.FlowCalls, art, obs, strs, log)
	}
	if err != nil {
		return fail("%v", err)
	}
	// the base row's flows and controls, by id: whether it is a flow, and its types and implicitness
	type base struct {
		flow, implicit bool
		typ, sink      string
	}
	bases := map[string]base{}
	for _, f := range m.Flows {
		bases[f.ID] = base{true, f.Implicit, table.FlowType(f), table.SinkType(f)}
	}
	for _, c := range table.Controls(m) {
		bases[c.ID] = base{false, false, table.ControlSource(m, c), c.Sink}
	}
	// the probe pass of the control rows (docs/SPEC.md §8): the controls whose sink takes more than one value over the probe strings. It runs
	// the controls only (-flows=SRCS:v1,v2): a flow variant may not survive a probe string (an index of len(s)-1 on the empty one), and the
	// mark is not for it. A control that does not survive fails the take.
	// For Go the driver sees a list of source values (-flows=SRCS:v1,v2): harness/rt/go/flow.go init sets sourceValue before the package
	// initialization only for one value, so here it stays -1 at init, and the probe pass relies on the controls not reading the source at init
	// (a package-level `var x = source()`); RunFlows sets the value of each pass before it runs a variant. (The comment is here, not in
	// flow.go: a file of the Go runtime is part of the Rust input hash of the fixtures with flow.)
	fns, ctrls := map[string]bool{}, []string{}
	for _, v := range rec.Variants {
		if bs, ok := bases[v.Base]; ok && !bs.flow {
			fns[v.Func] = bs.sink == table.TypeString
			ctrls = append(ctrls, v.Func)
		}
	}
	marks, err := StableMarks(func() (map[string]bool, error) {
		if len(fns) == 0 {
			return nil, nil
		}
		o, s, err := l.Flows(art, ProbeSources(), strings.Join(ctrls, ","))
		if err != nil {
			return nil, fmt.Errorf("probe pass: %w", err)
		}
		return sinkMarks(o, s, fns), nil
	})
	if err != nil {
		return fail("%v", err)
	}
	lines := strings.Split(string(src), "\n")
	otherLines := map[string][]string{}
	for n, b := range srcs {
		if n != l.File {
			otherLines[n] = strings.Split(string(b), "\n")
		}
	}
	var rows []string
	var union []Edge
	ctxOf := map[Edge]string{}
	siteDerived := map[Edge]bool{} // the edges whose site is read from the hops, not from the stack
	have := map[string]bool{}
	for _, v := range rec.Variants {
		bs, ok := bases[v.Base]
		if !ok || v.Ctx == "" || have[v.Func] {
			return fail("variant %s: base %q is not a flow or control of the base row, or it has no ctx, or it is twice in %s", v.Func, v.Base, ComboFile)
		}
		have[v.Func] = true
		if msg := checkFlow(id, v.Func, bs.flow, bs.sink, obs, strs); msg != "" {
			return fail("%s", msg)
		}
		flowID, combo := v.Base+"--"+v.Ctx, comboID(l.Name, id, v.Ctx)
		if ret {
			if msg := checkRet(v, obs, strs); msg != "" {
				return fail("%s", msg)
			}
			flowID, combo = flowID+"--"+RetDir, combo+":"+RetDir
		}
		row, err := flowRow(id, l.File, lines, otherLines, false, v.Func, flowID, bs.typ, bs.sink, v.Sink, bs.flow, bs.implicit)
		if err != nil {
			return fail("%v", err)
		}
		row["ctx"], row["combo"] = v.Ctx, combo
		if marks[v.Func] {
			row["value_dependent"] = true
		}
		if ret {
			row["dir"] = RetDir
		}
		if row["hops"] = v.Hops; v.Hops == nil {
			row["hops"] = []Hop{}
		}
		line, err := Canon(row)
		if err != nil {
			return fail("%v", err)
		}
		rows = append(rows, string(line))
		// the columns of the wrapped copy back to the committed file, and the edges per file of the site
		byFile := map[string][]rt.Call{}
		for _, c := range log[v.Func] {
			if c.File != "" && c.File != l.File && srcs[c.File] == nil {
				return fail("%s calls from %s, which is not a file of the fixture", v.Func, c.File)
			}
			byFile[c.File] = append(byFile[c.File], c)
		}
		var es []Edge
		for _, f := range sortedKeys(byFile) {
			if err := MapBack([]rt.Run{{Calls: byFile[f]}}, maps[f]); err != nil {
				return fail("%s: %v", v.Func, err)
			}
			fes, _ := edgesOf([]rt.Run{{Calls: byFile[f]}})
			if f == "" { // a listener of a default StreamController: no fixture frame, the site is the `add` (see listenerSite)
				for _, c := range byFile[f] {
					if e, ok := listenerSite(c, v, l.File); ok {
						es, siteDerived[e] = append(es, e), true
					}
				}
			}
			for _, e := range fes {
				if f != "" && f != l.File {
					e.File = f
				}
				es = append(es, e)
			}
		}
		for _, e := range es {
			if c, ok := ctxOf[e]; ok && c != v.Ctx {
				return fail("the call at line %d to %s is made in the contexts %s and %s", wrap.CommittedLine(e.Line), e.Callee, c, v.Ctx)
			} else if !ok {
				ctxOf[e] = v.Ctx
				union = append(union, e)
			}
		}
	}
	for fn := range obs {
		if !have[fn] {
			return fail("the driver ran %s, which %s does not list", fn, ComboFile)
		}
	}
	var res []Resolved
	resolve := func(kinds []string, es []Edge) ([]Resolved, error) {
		if l.ResolveFiles != nil {
			return l.ResolveFiles(srcs, l.File, kinds, es)
		}
		return l.Resolve(src, kinds, es)
	}
	// the callees that an async context declares as started by a construct that the base row does not list: the SDK's call of a Dart
	// callback (see sdkCallbacks), or the `go` statement that starts the goroutine of a Go context (see goStarts)
	declared := map[string][]string{}
	if l.Name == "go" {
		if set == setAsync {
			for c := range goStarts(rec.Variants) {
				declared[c] = []string{"go"}
			}
		}
		if set == setTry { // TRY-a: the function a deferred call runs (the handler of the context) is an implicit defer the base row does not list
			for c := range unwindCallees(rec.Variants) {
				declared[c] = []string{"defer"}
			}
		}
		if set == setDyn { // G22: the function that a reflect call reaches is called by reflect.Value.Call, an implicit std-callback the base row does not list
			for c := range goReflectCallees(rec.Variants) {
				declared[c] = []string{"std-callback"}
			}
		}
	} else if l.Name == "rust" {
		if set == setAsync {
			for c := range rustStarts(rec.Variants) {
				declared[c] = []string{"thread-spawn", "thread-scope"}
			}
		}
		if set == setTry { // TRY-a: the closure that `catch_unwind` runs is an implicit std-callback the base row does not list
			for c := range rustStarts(rec.Variants) {
				declared[c] = []string{"std-callback"}
			}
		}
	} else if set == setDyn { // G22: Function.apply calls the function it is given, an implicit std-callback the base row does not list; a `dynamic` call is explicit and needs no declaration
		for c := range dartApplyCallees(rec.Variants) {
			declared[c] = []string{"std-callback"}
		}
	} else {
		for c := range sdkCallbacks(rec.Variants) {
			declared[c] = []string{"await-std", "std-callback"}
		}
	}
	if len(declared) == 0 {
		res, err = resolve(row.ComboKinds(), union)
	} else { // the declared kinds count for the edges to those callees only; any other implicit call must be claimed by the row's own kinds
		seen := map[string]bool{}
		for _, e := range union {
			kinds := row.ComboKinds()
			seen[e.Callee] = true
			add, ok := declared[e.Callee]
			if ok {
				kinds = declaredKinds(set, kinds, add)
			}
			if ok && set != setDyn {
				if l.Name == "dart" && e.Via == "" { // the stack holds only the caller of the SDK, which called the callback
					e.Via = "std"
				}
			}
			r, rerr := resolve(kinds, []Edge{e})
			if ne := (*NotObservedError)(nil); errors.As(rerr, &ne) {
				rerr = nil
			}
			if err = rerr; err != nil {
				break
			}
			res = append(res, r...)
		}
		for _, cb := range sortedKeys(declared) { // a call whose stack has no frame of the fixture has no site: it would be dropped, not recorded
			if err == nil && !seen[cb] {
				err = fmt.Errorf("the callee %s that the context declares as started by a construct was not observed with a site in the fixture", cb)
			}
		}
	}
	// a combos fixture has no fixture() part, so a listed kind may go unobserved; the other checks stay
	if ne := (*NotObservedError)(nil); errors.As(err, &ne) {
		err = nil
	}
	if err != nil {
		return fail("%v", err)
	}
	calls, err = callLines(id, l.File, res, func(i int) map[string]any {
		m := map[string]any{"ctx": ctxOf[union[i]], "combo": comboID(l.Name, id, ctxOf[union[i]])}
		if ret {
			m["combo"], m["dir"] = m["combo"].(string)+":"+RetDir, RetDir
		}
		if siteDerived[union[i]] {
			m["derived"] = DerivedSite
		}
		return m
	})
	if err != nil {
		return fail("%v", err)
	}
	if err := checkHops(id, rec.Variants, calls); err != nil {
		return nil, nil, err
	}
	sort.Strings(rows)
	return []byte(strings.Join(rows, "")), calls, nil
}

// sdkCallbackHops are the hops of an async context whose callee is called by the SDK, not by the fixture: `Future.then` calls the callback
// and `Stream.listen` the listener. The call is an implicit one (an await-std: the stack ends at the `await` of the caller, via std) that the base row does not list, and the context
// declares it with the hop's callee. Only an edge to that callee is claimed this way; any other implicit call must still be claimed by
// the row's own kinds.
var sdkCallbackHops = map[string]bool{"then-callback": true, "stream-event": true}

// sdkCallbacks are the callees (as the edges name them) that the hops of the variants declare as called by the SDK.
func sdkCallbacks(vs []ComboVariant) map[string]bool {
	out := map[string]bool{}
	for _, v := range vs {
		for _, h := range v.Hops {
			if sdkCallbackHops[h.Edge] && h.Callee != "" {
				out[h.Callee] = true
			}
		}
	}
	return out
}

// DerivedSite is the value of the `derived` field of a combos calls row whose site is not seen in the stack but read from the fixture (§3).
const DerivedSite = "site"

// hopSiteRe splits a hop site "file:line:col".
var hopSiteRe = regexp.MustCompile(`^([^:]+):([1-9]\d*):([1-9]\d*)$`)

// listenerSite is the edge of the listener of a default (not sync) StreamController, which the SDK runs from a microtask: its stack has
// no frame of the fixture (checked on the Dart 3 VM: the awaiter chain of `await sub.asFuture()` is not part of StackTrace.current there),
// so the run gives no site. The site is the `add` that the variant's `stream-add` hop names, the call that delivers the event, as in the
// sync case; the row says `derived: "site"`. It only applies to a call with no fixture frame (File "", Line 0) of the callee that the
// variant's `stream-event` hop names, with the variant's `stream-add` hop: any other call of the fixture is not rewritten, and a listener
// with no `stream-add` hop keeps having no site, which fails the take. main is the fixture's own file: a hop in another file sets Edge.File.
func listenerSite(c rt.Call, v ComboVariant, main string) (Edge, bool) {
	if c.File != "" || c.Line != 0 || c.Init || c.Callee == "" {
		return Edge{}, false
	}
	var add string
	listens := false
	for _, h := range v.Hops {
		switch {
		case h.Edge == "stream-add":
			add = h.Site
		case h.Edge == "stream-event" && h.Callee == c.Callee:
			listens = true
		}
	}
	m := hopSiteRe.FindStringSubmatch(add)
	if !listens || m == nil {
		return Edge{}, false
	}
	line, _ := strconv.Atoi(m[2])
	col, _ := strconv.Atoi(m[3])
	e := Edge{Line: line, Col: col, Callee: c.Callee, Via: "std"}
	if m[1] != main { // the `add` is in another file of the fixture (xmod): the edge is there, as for an observed call
		e.File = m[1]
	}
	return e, true
}

// loopListeners are the callees that listenerSite gives a site to when std runs them from the event loop.
func loopListeners(vs []ComboVariant, main string) []string {
	out := map[string]bool{}
	for _, v := range vs {
		for _, h := range v.Hops {
			if _, ok := listenerSite(rt.Call{Callee: h.Callee}, v, main); ok {
				out[h.Callee] = true
			}
		}
	}
	return sortedKeys(out)
}

// goStartHops are the hops of a Go async context that name the function a `go` statement starts: the argument of `go f(x)`, and the
// receive of a channel that the goroutine's function makes (the `go` statement of `chan` passes the channel, not the value).
var goStartHops = map[string]bool{"arg-param": true, "chan-recv": true}

// goStarts are the callees that the hops of the variants declare as started by a `go` statement. A context's own goroutine function is
// the one call of its fixture the base row does not list as an implicit `go`; any other implicit call must still be claimed by the row.
func goStarts(vs []ComboVariant) map[string]bool {
	out := map[string]bool{}
	for _, v := range vs {
		for _, h := range v.Hops {
			if goStartHops[h.Edge] && h.Callee != "" {
				out[h.Callee] = true
			}
		}
	}
	return out
}

// unwindCallees are the callees that the unwind hops of the variants name: the function a `defer` of the context runs when the body unwinds
// (the handler that recovers, or the cleanup). Only an edge to one of them is claimed by the context's declared defer; any other implicit
// call must still be claimed by the row's own kinds. An unwind hop is no call of the value's path, so it is not in hopsWithCall.
func unwindCallees(vs []ComboVariant) map[string]bool {
	out := map[string]bool{}
	for _, v := range vs {
		for _, h := range v.Hops {
			if h.Edge == "unwind" && h.Callee != "" {
				out[h.Callee] = true
			}
		}
	}
	return out
}

// goReflectCallees are the callees that the arg-param hops of the variants of a dyn context name: the function a `reflect.Value.Call` runs.
// Only an edge to one of them is claimed by the context's declared std-callback; any other implicit call must still be claimed by the row.
func goReflectCallees(vs []ComboVariant) map[string]bool {
	out := map[string]bool{}
	for _, v := range vs {
		for _, h := range v.Hops {
			if h.Edge == "arg-param" && h.Callee != "" {
				out[h.Callee] = true
			}
		}
	}
	return out
}

// dartApplyCallees are the callees that the arg-param hops of the fn-apply variants name: the function a `Function.apply` runs. Only an edge to
// one of them is claimed by the context's declared std-callback; any other implicit call must still be claimed by the row.
func dartApplyCallees(vs []ComboVariant) map[string]bool {
	out := map[string]bool{}
	for _, v := range vs {
		for _, h := range v.Hops {
			if v.Ctx == "fn-apply" && h.Edge == "arg-param" && h.Callee != "" {
				out[h.Callee] = true
			}
		}
	}
	return out
}

// rustStarts are the callees that the hops of the variants declare as run by a thread: the closure that a `capture` hop names in the
// async contexts of Rust (the closure of `thread::spawn`, and of `s.spawn` and `thread::scope`). std runs it from the spawn, an implicit
// call that the base row does not list; the resolver reads the spawn from the text at the site (thread-spawn or thread-scope).
func rustStarts(vs []ComboVariant) map[string]bool {
	out := map[string]bool{}
	for _, v := range vs {
		for _, h := range v.Hops {
			if h.Edge == "capture" && h.Callee != "" {
				out[h.Callee] = true
			}
		}
	}
	return out
}

// retHopsOf is the order of the hops of a return-direction variant of the context ctx. A nest context <outer>+<inner> (G23) has the inner
// context's hops, then the outer's: the value comes back through the inner call first.
func retHopsOf(ctx string) ([]string, bool) {
	outer, inner, nested := strings.Cut(ctx, "+")
	if !nested {
		want, ok := retHops[ctx]
		return want, ok
	}
	o, okO := retHops[outer]
	i, okI := retHops[inner]
	return append(slices.Clone(i), o...), okO && okI
}

// checkRet is the check of a return-direction variant: its hops are the ones of its context in the order of retHopsOf, and its sink is
// called at most once per run(the rewrite keeps one result, which a second call would lose).
func checkRet(v ComboVariant, obs FlowObs, strs FlowStrObs) string {
	want, ok := retHopsOf(v.Ctx)
	if !ok {
		return fmt.Sprintf("variant %s: the context %q has no return direction", v.Func, v.Ctx)
	}
	var got []string
	for _, h := range v.Hops {
		got = append(got, h.Edge)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		return fmt.Sprintf("variant %s: the hops are %v, the return direction of %s has %v", v.Func, got, v.Ctx, want)
	}
	for _, traces := range obs[v.Func] {
		for _, t := range traces {
			if len(t) > 1 {
				return fmt.Sprintf("variant %s: the sink is called %d times in one run; the return direction takes one result (the row is todo until the rewrite is extended)", v.Func, len(t))
			}
		}
	}
	for _, traces := range strs[v.Func] {
		for _, t := range traces {
			if len(t) > 1 {
				return fmt.Sprintf("variant %s: the sink is called %d times in one run; the return direction takes one result (the row is todo until the rewrite is extended)", v.Func, len(t))
			}
		}
	}
	return ""
}

// comboID is the combo field of a row: <lang>-<fixture>@<ctx>.
func comboID(lang, id, ctx string) string { return lang + "-" + id + "@" + ctx }

// checkHops is the hop check (plan §3.2): the (site, callee) of every hop that is a call is a line of the calls truth.
func checkHops(id string, vs []ComboVariant, calls []byte) error {
	seen := map[[2]string]bool{}
	for _, l := range strings.Split(strings.TrimSuffix(string(calls), "\n"), "\n") {
		var c struct{ Site, Callee string }
		if err := json.Unmarshal([]byte(l), &c); err != nil {
			return err
		}
		seen[[2]string{c.Site, c.Callee}] = true
	}
	var errs []string
	for _, v := range vs {
		for _, h := range v.Hops {
			if hopsWithCall[h.Edge] && !seen[[2]string{h.Site, h.Callee}] {
				errs = append(errs, fmt.Sprintf("combo %s: %s: the %s hop (%s, %s) is not a call the runs saw", id, v.Func, h.Edge, h.Site, h.Callee))
			}
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return nil
}

// CheckComboFiles checks the truth files of combos/<lang>/truth (check-grammar -set combos): the flow rows are well formed, and every
// flow row has ctx, combo and hops, and every calls row ctx and combo, with the combo string of its fixture and ctx.
func CheckComboFiles(root, lang string) []string { return checkComboFiles(root, lang, "") }

// CheckComboRetFiles is CheckComboFiles for combos/<lang>/return/truth: every row also has dir "ret", and the combo string ends in ":ret".
func CheckComboRetFiles(root, lang string) []string { return checkComboFiles(root, lang, setReturn) }

func checkComboFiles(root, lang, set string) []string {
	ret := set == setReturn
	dir := filepath.Join(root, comboBase(lang, set), "truth")
	errs := CheckFlowDir(root, filepath.Join(comboBase(lang, set), "truth"))
	for _, kind := range []string{"flow", "calls"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*."+kind+".jsonl"))
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				errs = append(errs, err.Error())
				continue
			}
			for i, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
				var row map[string]any
				if l == "" || json.Unmarshal([]byte(l), &row) != nil {
					continue // CheckFlowDir reports a flow line that is not JSON
				}
				want := comboID(lang, fmt.Sprint(row["fixture"]), fmt.Sprint(row["ctx"]))
				if ret {
					want += ":" + RetDir
					if row["dir"] != RetDir {
						errs = append(errs, fmt.Sprintf("%s:%d: a return-direction row needs `dir`: %q", filepath.Base(f), i+1, RetDir))
					}
				}
				if twoDir(set) { // one tree for both directions: dir is "ret" or absent, and tells the combo string
					if d, has := row["dir"]; has && d != RetDir {
						errs = append(errs, fmt.Sprintf("%s:%d: `dir` is %q or absent, not %v", filepath.Base(f), i+1, RetDir, d))
					} else if has {
						want += ":" + RetDir
					}
					if c, _ := row["ctx"].(string); !treeCtxs[set][c] {
						errs = append(errs, fmt.Sprintf("%s:%d: a row of the %s tree has the ctx %q, not one of its contexts", filepath.Base(f), i+1, set, row["ctx"]))
					}
				}
				if set == setXmod && row["ctx"] != "xmod" && row["ctx"] != "xwork" && row["ctx"] != "xmod-deep" && row["ctx"] != "xmod-method" {
					errs = append(errs, fmt.Sprintf("%s:%d: a row of the xmod tree has the ctx %q, not an xmod context", filepath.Base(f), i+1, row["ctx"]))
				}
				if row["combo"] != want || row["ctx"] == nil || (kind == "flow" && row["hops"] == nil) {
					errs = append(errs, fmt.Sprintf("%s:%d: a %s row needs `ctx`, `combo` (%s)%s", filepath.Base(f), i+1, kind, want, map[bool]string{true: " and `hops`"}[kind == "flow"]))
				}
			}
		}
	}
	return errs
}

func sortedKeys[V any](m map[string]V) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// The Rust take of the xmod set (G17): combos/rust/xmod/fixtures/<id>/ is a cargo workspace of the crates app (fixture.rs, the driver) and
// lib (src/lib.rs, the callee); see harness/combos/rustxmod.go for the layout. It is built by `cargo build --offline --manifest-path
// <id>/Cargo.toml`, in the layout of a fixture of fixtures/rust (the manifests name the runtime from there), with a target directory per
// fixture, as the base set is. Cargo gives the frames paths below the workspace root, so a call from the app is in app/fixture.rs and one
// from the lib in lib/src/lib.rs: the paths of the rows. The runtime knows the fixture's file by its last segment (`fixture.rs`) and the lib
// as an extra file; xmodRustFlowCalls gives the first its path below <id>.
//
// This is in its own file, not in rust.go: a file of rustTakeGo moves the shared input hash of truth/rust, and the xmod set is not part of it.

const rustXmodMain = "app/fixture.rs"

func rustXmodLang(l *Lang) {
	l.File = rustXmodMain
	l.Extras = rustXmodExtras
	l.BuildExtra = rustXmodBuild
	flowCalls := l.FlowCalls
	l.FlowCalls = func(art string, sources []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		obs, strs, log, err := flowCalls(art, sources)
		for _, cs := range log {
			for i := range cs {
				if cs[i].File == "fixture.rs" {
					cs[i].File = rustXmodMain
				}
			}
		}
		return obs, strs, log, err
	}
}

// rustXmodExtras lists the .rs files of the workspace besides app/fixture.rs and the driver app/main.rs.
func rustXmodExtras(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if rel, e := filepath.Rel(dir, p); err == nil && e == nil && !d.IsDir() && strings.HasSuffix(rel, ".rs") && rel != rustXmodMain && rel != "app/main.rs" {
			out = append(out, filepath.ToSlash(rel))
		}
		return err
	})
	return out, err
}

func rustXmodBuild(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	dir := filepath.Join(tmp, id+".src")
	fx := filepath.Join(dir, "fixtures", "rust", id)
	src := filepath.Join(root, "combos", "rust", "xmod", "fixtures", id)
	err := filepath.WalkDir(src, func(path string, e os.DirEntry, err error) error {
		rel, rerr := filepath.Rel(src, path)
		if err != nil || rerr != nil || rel == rustXmodMain {
			return err
		}
		if e.IsDir() {
			return os.MkdirAll(filepath.Join(fx, rel), 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(fx, rel), b, 0o644)
	})
	if err != nil {
		return "", err
	}
	files := []string{}
	for rel, b := range extra {
		files = append(files, rel)
		if err := os.WriteFile(filepath.Join(fx, rel), b, 0o644); err != nil {
			return "", err
		}
	}
	sort.Strings(files)
	if err := os.WriteFile(filepath.Join(fx, rustXmodMain), wrapped, 0o644); err != nil {
		return "", err
	}
	if err := rustFlowMain(filepath.Join(fx, "app", "main.rs"), wrapped, files, true); err != nil {
		return "", err
	}
	abs, err := filepath.Abs(filepath.Join(root, "harness"))
	if err != nil {
		return "", err
	}
	if err := os.Symlink(abs, filepath.Join(dir, "harness")); err != nil {
		return "", err
	}
	if err := rustToolchain(abs); err != nil {
		return "", err
	}
	target := filepath.Join(tmp, id+".target")
	linkEnv, err := rustLinkEnv(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	cmd := exec.Command("cargo", "build", "--offline", "--quiet", "--manifest-path", filepath.Join(fx, "Cargo.toml"))
	cmd.Env = rustBuildEnv(append(os.Environ(), linkEnv...), target, id)
	cmd.Dir = filepath.Dir(abs) // the repository: its rust-toolchain.toml says which toolchain builds
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stderr, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("build: %w\n%s", err, stderr.Bytes())
	}
	return filepath.Join(target, "debug", id), nil
}

// asyncRuns is how many times the variants of an async fixture run per source value (G18): the first run is the take's, the others only
// have to see the same sink sequences.
const asyncRuns = 3

// checkRepeat runs the fixture asyncRuns-1 more times and fails when the sink sequences (ints and strings) of any variant differ from the
// first run's. A flaky row is fixed in its template, never dropped or accepted.
func checkRepeat(flowCalls func(string, []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error), art string, obs FlowObs, strs FlowStrObs, log map[string][]rt.Call) error {
	for i := 1; i < asyncRuns; i++ {
		o, s, lg, err := flowCalls(art, FlowSources)
		if err != nil {
			return fmt.Errorf("run %d of %d: %w", i+1, asyncRuns, err)
		}
		if fn := firstDiff(obs, o, strs, s, log, lg); fn != "" {
			return fmt.Errorf("determinism: %s: the sinks or calls of run %d differ from run 1 (%d runs per source value)", fn, i+1, asyncRuns)
		}
	}
	return nil
}

// firstDiff names the first variant (by name) whose sink sequences or calls differ between two runs, or "" when none does. The calls are
// compared as a multiset: the order of two calls on different goroutines is not part of the truth, but a call that appears or vanishes is.
func firstDiff(o1, o2 FlowObs, s1, s2 FlowStrObs, l1, l2 map[string][]rt.Call) string {
	names := map[string]bool{}
	for _, m := range []map[string]bool{keysOf(o1), keysOf(o2), keysOf(s1), keysOf(s2), keysOf(l1), keysOf(l2)} {
		for k := range m {
			names[k] = true
		}
	}
	for _, fn := range sortedKeys(names) {
		if !reflect.DeepEqual(o1[fn], o2[fn]) || !reflect.DeepEqual(s1[fn], s2[fn]) || !reflect.DeepEqual(callSet(l1[fn]), callSet(l2[fn])) {
			return fn
		}
	}
	return ""
}

func keysOf[V any](m map[string]V) map[string]bool {
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}

func callSet(cs []rt.Call) map[rt.Call]int {
	out := map[rt.Call]int{}
	for _, c := range cs {
		out[c]++
	}
	return out
}

// declaredKinds is how the kinds that a context declares for a callee combine with the row's own kinds: in the dyn set they replace them (a
// reflect call is claimed by the context's std-callback alone: the row's own kinds, tostring and std-callback, match the same call node and
// would make it ambiguous); in the others they are added (a callback of `Future.then` shows its suspended caller at the `await`: await-std;
// one of `Stream.listen` the call of the SDK that delivers the event: std-callback).
func declaredKinds(set string, row, add []string) []string {
	if set == setDyn {
		return add
	}
	kinds := slices.Clone(row)
	for _, k := range add {
		if !slices.Contains(kinds, k) {
			kinds = append(kinds, k)
		}
	}
	return kinds
}
