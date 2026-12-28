package truth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/yagihash/rivus-bench/harness/gen"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// The Dart truth is taken like the Go one (§2.3, §2.4) with the Dart SDK only. The
// driver (harness/rt/dart/lib/rt.dart) reports the real column of every call site from the
// stack trace, so nothing is restored from the source. Each fixture is compiled once to
// a kernel file (`dart compile kernel`), which is then run in both assert modes and,
// for fresh_process rows, once per sequence.

// A dartConstruct says whether the source text from a call site's position on (the rest
// of the line) is the construct that makes the implicit call of one kind. A kind is
// added here together with the template that needs it (like `constructs` for Go).
type dartConstruct func(text string, e dartEdge) bool

// A dartEdge is an observed edge with what the resolver learns from the source (not in Edge: that file is in the Rust input hash).
type dartEdge struct {
	Edge
	SyncStar bool // the callee is declared `sync*`
}

var dartConstructs = map[string]dartConstruct{
	// std-callback: a function of the fixture that the SDK calls (List.forEach, List.sort's
	// comparator); the site is the call of the SDK function in the fixture. The iterable of a for-in (`for (x in f(a))`) is
	// not one when the callee is a sync* generator: that site is sync-star-iterate's. `for (x in xs.map(f))` is one: f is an
	// ordinary function that the SDK calls.
	"std-callback": func(text string, e dartEdge) bool {
		return e.Via == "std" && !(e.ForIn && e.SyncStar) && sdkCallRe.MatchString(text)
	},
	// dep-callback: a function of the fixture that the hosted dependency of the hostdep axis calls; the site is the call in the
	// fixture that entered the dependency, or, when the dependency calls the closure after it has suspended (hostdep--async), the `await`
	// where the fixture function waits (SPEC §3); the runtime says who called (via "dep")
	"dep-callback": func(_ string, e dartEdge) bool { return e.Stmt == 0 && e.Via == "dep" },
	// the callee ran in the lazy initializer of a `late` variable, a top-level variable or a static field: the run says so (Stmt), the
	// site is the read that triggered it (§2.3)
	"lazy-init": func(_ string, e dartEdge) bool { return e.Stmt != 0 },
	// the body of a sync* generator, which runs when a for-in loop asks its iterator for the first element: the site is the
	// iterable of the loop, the caller the SDK's iterator of sync*
	"sync-star-iterate": func(_ string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "std" && e.ForIn && e.SyncStar
	},
	// the body of an async* generator, which runs when an `await for` listens to its stream: the site is the `await` of the loop
	"await-for": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "" && strings.HasPrefix(text, "await for")
	},
	// the body of a generator that a `yield*` of another generator runs: the site is the `yield*`
	"yield-star": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "" && strings.HasPrefix(text, "yield*")
	},
	// the body of an async* generator that an SDK stream consumer (`await s.toList()`) starts, or a closure of the fixture
	// that an SDK stream consumer calls while the function is suspended at its `await` (the predicate of Stream.firstWhere,
	// the callback of `.then` in the async combos):
	// the stack of the run ends at that `await`, so that is the site
	"await-std": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "std" && strings.HasPrefix(text, "await ")
	},
	// a getter call: the name at the site, not called
	"getter": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "" && wordAt(strings.TrimPrefix(text, "."), calleeName(e.Callee)) && !e.Setter && !explicitCall("", text, e.Callee, "", "")
	},
	// a setter call (the callee is declared `set`): the name at the site, assigned (`v = 1`,
	// `x.v += 1`), or the operator of a compound assignment (`v += 1` on a variable). A probe may name the setter `s=`: the `=` is
	// not part of the name written at the site.
	"setter": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "" && e.Setter && (wordAt(text, strings.TrimSuffix(calleeName(e.Callee), "=")) && assignRe.MatchString(text) || compoundRe.MatchString(text))
	},
	// an operator method: the operator token at the site (`+`, `+=`, `[` for `[]` and `[]=`); a
	// constant pattern's == is reported at the constant (`case const Num(5)`), which is not the token
	"operator": func(text string, e dartEdge) bool {
		n := calleeName(e.Callee)
		if strings.HasPrefix(n, "[]") {
			n = "["
		}
		return e.Stmt == 0 && e.Via == "" && !wordChar(n[0]) && (strings.HasPrefix(text, n) || n == "==")
	},
	// call() of an object called like a function: the "(" of the arguments is the site
	"call": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "" && calleeName(e.Callee) == "call" && argListRe.MatchString(text)
	},
	// the implicit super() of a generative constructor: the stack has no position for the subclass
	// constructor, only its name (Ctor); the site is that constructor's name in its declaration, found by ctorSite
	"super-ctor": func(_ string, e dartEdge) bool { return e.Ctor != "" },
	// a constructor called because another constructor of the object redirects to it: the
	// target of a redirecting factory, `this(...)`. The runtime gives the site of the creation
	// expression that started it: the constructor's name, the part after the dot of a named one.
	"redirect-ctor": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "" && ctorSiteRe.MatchString(text)
	},
	// a getter called by a field of an object pattern (`A(x: var v)`, `A(:var v)`): the
	// stack reports the colon of the field, not its name
	"pattern-getter": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "" && strings.HasPrefix(text, ":")
	},
	// toString() called by string interpolation: the site is the string literal, the
	// caller is the standard library's interpolation
	"tostring": func(text string, e dartEdge) bool {
		return e.Stmt == 0 && e.Via == "std" && calleeName(e.Callee) == "toString" && (strings.HasPrefix(text, "'") || strings.HasPrefix(text, `"`))
	},
}

var calleeAtRe = regexp.MustCompile(`^(.*):(\d+):(\d+) `)

// declaredSet reports whether the callee id "<file>:L:C name" is declared with `set`; files are the lines of each source by path.
func declaredSet(files map[string][]string, callee string) bool {
	m := calleeAtRe.FindStringSubmatch(callee)
	if m == nil {
		return false
	}
	lines := files[m[1]]
	l, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	if l < 1 || l > len(lines) || c < 1 || c > len(lines[l-1])+1 {
		return false
	}
	return strings.HasSuffix(strings.TrimSpace(lines[l-1][:c-1]), "set")
}

var syncStarRe = regexp.MustCompile(`^\s*sync\s*\*`)

// getterSyncStarRe matches the name of a getter followed by `sync*`.
var getterSyncStarRe = regexp.MustCompile(`^[\w$]+\s*sync\s*\*`)

// declaredSyncStar reports whether the callee id "<file>:L:C name" is a function declared `sync*`: the text after the
// parameter list (the parentheses that follow the name, balanced) starts with `sync*`.
func declaredSyncStar(files map[string][]string, callee string) bool {
	m := calleeAtRe.FindStringSubmatch(callee)
	if m == nil {
		return false
	}
	lines := files[m[1]]
	l, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	if l < 1 || l > len(lines) || c < 1 || c > len(lines[l-1])+1 {
		return false
	}
	text := strings.Join(lines[l-1:], "\n")[c-1:]
	if getterSyncStarRe.MatchString(text) { // `get g sync* {...}`: a getter has no parameter list
		return true
	}
	depth, started := 0, false
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '(':
			depth++
			started = true
		case ')':
			depth--
			if started && depth == 0 {
				return syncStarRe.MatchString(text[i+1:])
			}
		case '{', ';':
			if !started {
				return false
			}
		}
	}
	return false
}

// wordChar reports whether c can be part of a word.
func wordChar(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// wordAt reports whether text starts with the whole word w.
func wordAt(text, w string) bool {
	return regexp.MustCompile(`^` + regexp.QuoteMeta(w) + `\b`).MatchString(text)
}

var ctorSiteRe = regexp.MustCompile(`^(?:(?:new|const)\s+)?[\w$]+\s*(?:<[^>()]*>)?\s*\(`)

var compoundRe = regexp.MustCompile(`^(?:\?\?|[-+*/%&|^]|~/|<<|>>>?)=`)

var assignRe = regexp.MustCompile(`^[\w$]+\s*(?:\?\?|[-+*/%&|^]|~/|<<|>>>?)?=[^=]`)

var sdkCallRe = regexp.MustCompile(`^\.?[\w$]+\s*(?:<[^>()]*>)?\s*\(`)

// the iterable of a for-in may be a receiver chain (`for (x in h.outer())`): the site is the method name after it
var forInRe = regexp.MustCompile(`\bin\s*(?:[\w$]+\s*\.\s*)*$`)

var lateRe = regexp.MustCompile(`\blate\b`)

// calleeName is the last word of a callee id "file:line:col T.m": the name written at
// a call.
func calleeName(callee string) string {
	n := callee[strings.LastIndex(callee, " ")+1:]
	return n[strings.LastIndex(n, ".")+1:]
}

// exprCallRe is the start of a call of an expression that holds a closure: the site is the
// "(" of its arguments (`f(1)`, `f<T>(1)`, `(() {...})()`), and the callee expression may
// be in front of it. argListRe is the same without a callee expression: the site of a call
// of a tear-off.
var (
	exprCallRe = regexp.MustCompile(`^(?:[\w$]+(?:\s*\.\s*[\w$]+)*\s*)?(?:<[^>()]*>)?\s*\(`)
	argListRe  = regexp.MustCompile(`^(?:<[^>()]*>)?\s*\(`)
)

// tornOff reports whether the fixture refers to name as a value (`apply(name, 1)`,
// `var g = name;`, `name<int>;`, `C.new;` for the unnamed constructor C), not only by calling or declaring it.
func tornOff(src, name string) bool {
	re, ok := tornOffRes.Load(name)
	if !ok {
		re, _ = tornOffRes.LoadOrStore(name, regexp.MustCompile(`\b`+regexp.QuoteMeta(name)+`\b(?:\s*<[^>()]*>)?(?:\s*\.\s*new\b)?\s*[,;)]`))
	}
	return re.(*regexp.Regexp).MatchString(src)
}

// tornOffRes caches the regexp of each name: explicitCall asks for the same few names for every edge.
var tornOffRes sync.Map

// explicitCall reports whether text, the source from a site on, is a call of the callee:
// [qualifier[<type args>].]name[<type args>]( by its name; a call of a closure (the callee is a function
// literal) through a variable or at once, `(expr)(`; or a call of a tear-off, which the
// fixture refers to as a value, through a variable or parameter. Nothing else is made
// explicit by its shape: the site of an implicit call can start like a call (`for (var x in
// C())` calls the iterator of C there), and an object's call() stays implicit.
//
// cls and super are the class around the site and its superclass: `this(` calls the unnamed constructor of cls, `super(` that of super.
func explicitCall(src, text, callee, cls, super string) bool {
	name := calleeName(callee)
	// an unnamed constructor is written as the class (`Cfg(1)`); a dot shorthand starts with "."
	written := regexp.QuoteMeta(name)
	if name == "new" {
		if cls := callee[strings.LastIndex(callee, " ")+1:]; strings.Contains(cls, ".") {
			written = `(?:new|` + regexp.QuoteMeta(cls[:strings.LastIndex(cls, ".")]) + `)`
		}
	}
	// `super(...)` and `this(...)` in an initializer list call an unnamed constructor (named like its class) by keyword
	var kws []string
	if name == super {
		kws = append(kws, "super")
	}
	if name == cls {
		kws = append(kws, "this")
	}
	if len(kws) > 0 {
		written = `(?:` + strings.Join(kws, "|") + `|` + written + `)`
	}
	re := regexp.MustCompile(`^\.?(?:[\w$]+\s*(?:<[^>()]*>)?\s*\.\s*|new\s+|const\s+)*` + written + `\s*(?:<[^>()]*>)?\s*\(`)
	if re.MatchString(text) {
		return true
	}
	if name == "func-lit" {
		return exprCallRe.MatchString(text)
	}
	return name != "call" && argListRe.MatchString(text) && tornOff(src, name)
}

var classDeclRe = regexp.MustCompile(`^\s*(?:(?:abstract|base|final|sealed|interface|mixin)\s+)*class\s+([\w$]+)`)

// ctorSite finds where the implicit super() of the constructor ctor ("Sub" or "Sub.named") is
// made (§2.3): the constructor's name in its declaration (the part after the dot of a named
// one), or the class name when the class has no written constructor. It returns line and column.
func ctorSite(lines []string, ctor string) (int, int, error) {
	cls, name, named := strings.Cut(ctor, ".")
	// the capture is the name written at the declaration: the class, or the part after the dot of a named constructor
	declRe := regexp.MustCompile(`^\s*(?:const\s+)?(` + regexp.QuoteMeta(cls) + `)\s*\(`)
	if named {
		declRe = regexp.MustCompile(`^\s*(?:const\s+)?` + regexp.QuoteMeta(cls) + `\s*\.\s*(` + regexp.QuoteMeta(name) + `)\s*\(`)
	}
	for i, l := range lines {
		code := gen.Code(l)
		m := classDeclRe.FindStringSubmatchIndex(code)
		if m == nil || code[m[2]:m[3]] != cls {
			continue
		}
		// the class body ends where its braces close; a constructor is a member of the class, at depth 1
		depth, opened := 0, false
		for j := i; j < len(lines) && (!opened || depth > 0); j++ {
			c := gen.Code(lines[j])
			if d := declRe.FindStringSubmatchIndex(c); j > i && opened && depth == 1 && d != nil {
				return j + 1, d[2] + 1, nil
			}
			opened = opened || strings.Contains(c, "{")
			depth += strings.Count(c, "{") - strings.Count(c, "}")
		}
		return i + 1, m[2] + 1, nil
	}
	return 0, 0, fmt.Errorf("no class %s in the fixture", cls)
}

// ctorOwners returns the class around the 1-based line (its name and its superclass's, "" if none),
// the only classes `this(` and `super(` can call the unnamed constructor of.
func ctorOwners(lines []string, line int) (cls, super string) {
	for i := line - 1; i >= 0 && i < len(lines); i-- {
		if strings.HasPrefix(lines[i], "}") {
			return "", ""
		}
		code := gen.Code(lines[i])
		if m := classDeclRe.FindStringSubmatch(code); m != nil {
			if s := extendsRe.FindStringSubmatch(code); s != nil {
				super = s[1]
			}
			return m[1], super
		}
	}
	return "", ""
}

var extendsRe = regexp.MustCompile(`\bextends\s+([\w$]+)`)

// ResolveDart classifies the observed edges (§2.3, checked both ways). An edge is
// explicit when it has no via and the source at its position is a call of its callee.
// Every other edge is implicit: exactly one kind listed in the row must claim the
// source at its position; a listed kind that no edge uses fails.
func ResolveDart(src []byte, kinds []string, edges []Edge) ([]Resolved, error) {
	return ResolveDartFiles(map[string][]byte{"fixture.dart": src}, "fixture.dart", kinds, edges)
}

// ResolveDartFiles is ResolveDart for a fixture of several files (the combos set): srcs are the sources by path, and an edge's site is
// in srcs[e.File], or in srcs[main] when it has no File.
func ResolveDartFiles(srcs map[string][]byte, main string, kinds []string, edges []Edge) ([]Resolved, error) {
	all := map[string][]string{}
	for f, b := range srcs {
		all[f] = strings.Split(string(b), "\n")
	}
	for _, k := range kinds {
		if dartConstructs[k] == nil {
			return nil, fmt.Errorf("implicit_calls: unknown kind %q", k)
		}
	}
	// a tear-off may be named in another library than the call (a factory or main registers it, the call is elsewhere)
	var paths []string
	for f := range srcs {
		paths = append(paths, f)
	}
	sort.Strings(paths)
	var every strings.Builder
	for _, f := range paths {
		every.Write(srcs[f])
		every.WriteByte('\n')
	}
	var out []Resolved
	used := map[string]bool{}
	for _, e := range edges {
		file := e.File
		if file == "" {
			file = main
		}
		src, lines := srcs[file], all[file]
		if src == nil {
			return nil, fmt.Errorf("%s: no source of %s", e.Callee, file)
		}
		at := fmt.Sprintf("%s (site %s:%d:%d)", e.Callee, file, e.Line, e.Col)
		var stmtCol int
		if e.Ctor != "" {
			var err error
			if e.Line, e.Col, err = ctorSite(lines, e.Ctor); err != nil {
				return nil, fmt.Errorf("%s: %w", at, err)
			}
		}
		if e.Stmt != 0 {
			if e.Line < 1 {
				return nil, fmt.Errorf("%s: the read of a local late variable has no position in the stack (§2.3)", at)
			}
			if e.Stmt > len(lines) {
				return nil, fmt.Errorf("%s: the stmt is outside the fixture", at)
			}
			// the declaration starts at its `late` keyword, else at its first token
			code := gen.Code(lines[e.Stmt-1])
			ms := lateRe.FindAllStringIndex(code, -1)
			switch {
			case len(ms) == 1:
				stmtCol = ms[0][0] + 1
			case len(ms) == 0 && strings.Contains(code, "=") && strings.TrimSpace(code) != "":
				stmtCol = len(code) - len(strings.TrimLeft(code, " \t")) + 1
			default:
				return nil, fmt.Errorf("%s: line %d is not one declaration with an initializer (%d `late` keywords)", at, e.Stmt, len(ms))
			}
		}
		if e.Line < 1 || e.Line > len(lines) || e.Col < 1 || e.Col > len(lines[e.Line-1])+1 {
			return nil, fmt.Errorf("%s: the site is outside the fixture", at)
		}
		text := lines[e.Line-1][e.Col-1:]
		off := 0
		for _, l := range lines[:e.Line-1] {
			off += len(l) + 1
		}
		off += e.Col - 1
		e.ForIn = forInRe.MatchString(string(src[:off]))
		cls, super := ctorOwners(lines, e.Line)
		e.Setter = declaredSet(all, e.Callee)
		r := Resolved{Edge: e, StmtCol: stmtCol}
		if e.Ctor != "" { // stmt is the same position as the site: the cause of the call is the constructor (§2.3)
			r.Stmt, r.StmtCol = e.Line, e.Col
		}
		if e.Via != "" || e.Stmt != 0 || e.Ctor != "" || !explicitCall(every.String(), text, e.Callee, cls, super) {
			r.Implicit = true
			var ks []string
			syncStar := declaredSyncStar(all, e.Callee)
			for _, k := range kinds {
				if dartConstructs[k](text, dartEdge{e, syncStar}) && (e.Ctor == "") == (k != "super-ctor") {
					ks = append(ks, k)
				}
			}
			if len(ks) != 1 {
				return nil, fmt.Errorf("%s: an observed implicit call that %d of the implicit_calls kinds %v claim, need exactly one", at, len(ks), kinds)
			}
			r.Kind = ks[0]
			switch r.Kind { // via_entry from the source, never from the stack frames (§2.3)
			case "std-callback", "await-std":
				var err error
				if r.ViaEntry, err = staticViaEntry(srcs, file, text, off); err != nil {
					return nil, fmt.Errorf("%s: %w", at, err)
				}
			case "tostring":
				r.ViaSyntax = syntaxInterpolation
			case "sync-star-iterate":
				r.ViaSyntax = syntaxSyncStarIter
			}
			used[r.Kind] = true
		}
		out = append(out, r)
	}
	var missing []string
	for _, k := range kinds {
		if !used[k] {
			missing = append(missing, k)
		}
	}
	if sort.Strings(missing); len(missing) > 0 {
		return out, &NotObservedError{Kinds: missing}
	}
	return out, nil
}

// Asserts is the one view of the program of a run: Dart's `assert` runs only with
// --enable-asserts.
const (
	modeAsserts   = "asserts"
	modeNoAsserts = "no_asserts"
)

// DartLang is the Dart part of the truth flow: each fixture is compiled once to a
// kernel file, which is run with asserts enabled (the primary truth) and without.
var DartLang = Lang{
	Name:    "dart",
	File:    "fixture.dart",
	Modes:   []string{modeAsserts, modeNoAsserts},
	Wrap:    wrap.Dart,
	Build:   dartBuild,
	Run:     dartRun,
	Resolve: ResolveDart,
	Spans:   DartProjections,
	Meta:    dartMeta,
	Flows:   dartFlows,
	// for the combos set (combos.go)
	FlowCalls:     dartFlowCalls,
	AllowFromLoop: dartAllowFromLoop,
	ResolveFiles:  ResolveDartFiles,
	Extras:        dartExtras,
	BuildExtra:    dartBuildExtra,
}

// dartAllowFromLoop is l with runs that let std call the named functions from the event loop: any other such call fails the
// run (harness/rt/dart/lib/rt.dart).
func dartAllowFromLoop(l Lang, callees []string) Lang {
	arg := []string{"--from-loop", strings.Join(callees, ",")}
	l.Flows = func(dill string, sources []int, only string) (FlowObs, FlowStrObs, error) {
		obs, strs, _, err := dartFlowsCalls(dill, sources, only, false, arg...)
		return obs, strs, err
	}
	l.FlowCalls = func(dill string, sources []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		return dartFlowsCalls(dill, sources, "", true, arg...)
	}
	return l
}

// dartFlows runs the variants of a fixture with each source value (§4); the driver does the
// exploring and prints the sink traces.
func dartFlows(dill string, sources []int, only string) (FlowObs, FlowStrObs, error) {
	obs, strs, _, err := dartFlowsCalls(dill, sources, only, false)
	return obs, strs, err
}

// dartFlowCalls is dartFlows that also returns the call log of each variant (`--flow-calls`), over all its runs and source values.
func dartFlowCalls(dill string, sources []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
	return dartFlowsCalls(dill, sources, "", true)
}

func dartFlowsCalls(dill string, sources []int, only string, calls bool, extra ...string) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
	var ss []string
	for _, v := range sources {
		ss = append(ss, strconv.Itoa(v))
	}
	arg := strings.Join(ss, ",")
	if only != "" { // the fresh-process mode: one source value and one variant (§4.3)
		arg += ":" + only
	}
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), driveTimeout)
	defer cancel()
	args := []string{"run", "--enable-asserts", dill, "--flows", arg}
	if calls {
		args = append(args, "--flow-calls")
	}
	cmd := exec.CommandContext(ctx, "dart", append(args, extra...)...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, nil, nil, fmt.Errorf("flow check: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var o struct {
		Flows   FlowObs              `json:"flows"`
		Strings FlowStrObs           `json:"strings"`
		Calls   map[string][]rt.Call `json:"calls"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &o); err != nil {
		return nil, nil, nil, fmt.Errorf("flow check output: %w", err)
	}
	return o.Flows, o.Strings, o.Calls, nil
}

// dartBuild compiles the wrapped copy of the fixture. The copy stands in a temporary tree
// with the layout of the repository: the committed main.dart, the wrapped fixture.dart, a link
// to harness/ and a package_config.json that resolves package:rivus_bench_rt to the real runtime
// package (written here, so that no pub run is needed).
func dartBuild(root, id, tmp string, wrapped []byte) (string, error) {
	return dartBuildIn(filepath.Join("fixtures", "dart"), root, id, tmp, wrapped, nil)
}

// dartBuildExtra builds a fixture of the combos set: its files are in combos/dart/fixtures/<id>, and extra are its other wrapped files
// by path (a part file, a library in a subdirectory).
func dartBuildExtra(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	return dartBuildIn(filepath.Join("combos", "dart", "fixtures"), root, id, tmp, wrapped, extra)
}

// dartExtras lists the .dart files of a combo fixture's directory besides fixture.dart and the driver main.dart, as paths below it.
func dartExtras(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if rel, e := filepath.Rel(dir, p); err == nil && e == nil && !d.IsDir() && strings.HasSuffix(rel, ".dart") && rel != "fixture.dart" && rel != "main.dart" {
			out = append(out, filepath.ToSlash(rel))
		}
		return err
	})
	return out, err
}

// dartBuildIn is dartBuild for the fixture in dir0/<id> of the repository (fixtures/dart, or combos/dart/fixtures).
func dartBuildIn(dir0, root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	dir := filepath.Join(tmp, id+".src")
	fx := filepath.Join(dir, "fixtures", "dart", id)
	if err := os.MkdirAll(fx, 0o755); err != nil {
		return "", err
	}
	main, err := os.ReadFile(filepath.Join(root, dir0, id, "main.dart"))
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(fx, "main.dart"), main, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(fx, "fixture.dart"), wrapped, 0o644); err != nil {
		return "", err
	}
	for rel, b := range extra {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(fx, rel)), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(fx, rel), b, 0o644); err != nil {
			return "", err
		}
	}
	abs, err := filepath.Abs(filepath.Join(root, "harness"))
	if err != nil {
		return "", err
	}
	if err := os.Symlink(abs, filepath.Join(dir, "harness")); err != nil {
		return "", err
	}
	lv := strings.Join(strings.SplitN(strings.TrimPrefix(gen.DartSDK, "^"), ".", 3)[:2], ".")
	cfg := fmt.Sprintf(`{"configVersion":2,"packages":[{"name":"rivus_bench_rt","rootUri":%q,"packageUri":"lib/","languageVersion":%q},`+
		`{"name":"rivus_bench_dart_fixtures","rootUri":"../","packageUri":"lib/","languageVersion":%q},`+
		`{"name":"rb_hostdep","rootUri":%q,"packageUri":"lib/","languageVersion":%q}]}`,
		fileURI(filepath.Join(abs, "rt", "dart")), lv, lv,
		fileURI(filepath.Join(abs, strings.TrimPrefix(DartPubCache, "harness/"), "hosted", "example.invalid", "rb_hostdep-1.0.0")), lv)
	if err := os.MkdirAll(filepath.Join(dir, "fixtures", "dart", ".dart_tool"), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "fixtures", "dart", ".dart_tool", "package_config.json"), []byte(cfg), 0o644); err != nil {
		return "", err
	}
	return dartCompile(filepath.Join(tmp, id+".dill"), filepath.Join(fx, "main.dart"))
}

// DartPubCache is the pub cache of the hosted dependencies of the Dart fixtures, below the repository root (docs/SPEC.md §11). It is
// outside axes/dart, so that a tool with that directory as its application does not count the dependency as the project's code.
const DartPubCache = "harness/rt/dart-pubcache"

// fileURI is the file: URI of path, escaped, so that a path with a space or `%` stays a URI.
func fileURI(path string) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
}

// dartCompile compiles main to the kernel file dill (the package config is found next to it).
func dartCompile(dill, main string) (string, error) {
	cmd := exec.Command("dart", "compile", "kernel", "-o", dill, main)
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stderr, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("compile: %w\n%s", err, stderr.Bytes())
	}
	return dill, nil
}

var (
	sdkLine     = regexp.MustCompile(`(?m)^\s*sdk:\s*['"]?(?:\^|>=)?\s*(\d+\.\d+\.\d+)`)
	dartVerRe   = regexp.MustCompile(`Dart SDK version: (\d+\.\d+\.\d+\S*) \((\w+)\)`)
	pubspecAt   = []string{"fixtures/dart/pubspec.yaml", "grammar/dart/pubspec.yaml"}
	dartAsserts = "enabled"
)

// dartMeta is truth/dart/_meta.json. lang_version is the SDK lower bound of the pubspec
// that pins the language: fixtures/dart/pubspec.yaml if there is one, else the one of
// the grammar lister. The toolchain is `dart --version` without its date and platform
// (the truth must not depend on the platform).
func dartMeta(root string) ([]byte, error) {
	var ver string
	for _, p := range pubspecAt {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			continue
		}
		m := sdkLine.FindSubmatch(b)
		if m == nil {
			return nil, fmt.Errorf("%s has no sdk constraint", p)
		}
		ver = string(m[1])
		break
	}
	if ver == "" {
		return nil, fmt.Errorf("no pubspec.yaml with the SDK constraint (%v)", pubspecAt)
	}
	out, err := exec.Command("dart", "--version").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("dart --version: %w", err)
	}
	m := dartVerRe.FindSubmatch(out)
	if m == nil {
		return nil, fmt.Errorf("cannot read the version from %q", out)
	}
	return Canon(map[string]any{"asserts": dartAsserts, "flow_sources": FlowSources, "k_loop_bound": gen.K, "lang": "dart", "lang_version": ver,
		"max_d": gen.MaxD, "schema": 1, "toolchain": string(m[1]) + " (" + string(m[2]) + ")"})
}

func dartRun(dill, mode string, fresh bool) ([]rt.Run, error) {
	args := []string{"run"}
	if mode == modeAsserts {
		args = append(args, "--enable-asserts")
	}
	args = append(args, dill)
	if !fresh {
		return drive("dart", args...)
	}
	return Walk(func(p []bool) (rt.Run, error) {
		rs, err := drive("dart", append(append([]string{}, args...), "--seq", rt.FormatSeq(p))...)
		if err != nil || len(rs) != 1 {
			return rt.Run{}, fmt.Errorf("--seq %q: %v (%d runs)", rt.FormatSeq(p), err, len(rs))
		}
		return rs[0], nil
	})
}

var dartProbeRe = regexp.MustCompile(`^\s*p\('([^']*)'\);`)

// dartFuncSpans lists the functions of a Dart fixture: a block whose first line is the
// probe `p('<id>');` is a function body (declaration, closure, §2.3). Strings and comments
// are stripped as the generator does (gen.Code), and the braces are matched from the
// probe's line: the block is the innermost one open there.
func dartFuncSpans(src []byte) ([]funcSpan, error) {
	return braceFuncSpans("fixture.dart", src, dartProbeRe, gen.Code)
}

// braceFuncSpans lists the functions of a fixture of a language with braces: a block whose
// first line matches probe (its first group is the function's id) is a function body.
// strip removes the strings and comments of a line (the language's gen.Code).
func braceFuncSpans(file string, src []byte, probe *regexp.Regexp, strip func(string) string) ([]funcSpan, error) {
	type open struct {
		line int
		id   string
	}
	var stack []open
	var out []funcSpan
	prev := "" // the previous line with code: it opens the block of a probe
	for i, l := range strings.Split(string(src), "\n") {
		line := i + 1
		if m := probe.FindStringSubmatch(l); m != nil {
			if len(stack) == 0 || stack[len(stack)-1].id != "" || !strings.HasSuffix(prev, "{") {
				return nil, fmt.Errorf("%s:%d: probe %s is not the first statement of a block", file, line, m[1])
			}
			stack[len(stack)-1].id = m[1]
		}
		if c := strings.TrimSpace(strip(l)); c != "" {
			prev = c
		}
		for _, c := range strip(l) {
			switch c {
			case '{':
				stack = append(stack, open{line: line})
			case '}':
				if len(stack) == 0 {
					return nil, fmt.Errorf("%s:%d: unmatched }", file, line)
				}
				b := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if b.id != "" {
					out = append(out, funcSpan{b.id, b.line, line})
				}
			}
		}
	}
	if len(stack) > 0 {
		return nil, fmt.Errorf("%s: unmatched {", file)
	}
	return out, nil
}

// DartProjections is Projections for a Dart fixture (§2.4).
func DartProjections(src []byte, runs []rt.Run) (map[string][]rt.CFGRun, error) {
	spans, err := dartFuncSpans(src)
	if err != nil {
		return nil, err
	}
	return project(spans, runs)
}

// BodilessCtorsFile is the list of the constructors of the fixtures that have no body (the format is docs/SPEC.md §2.2). It is
// read from the source with the analyzer (grammar/dart/bin/bodiless_ctors.dart), sorted, and kept in truth/dart.
//
// Why it is read and not observed. A probe can only stand in a constructor with a body (edges are to probed functions), so a run
// never reports a call to these constructors, whoever calls them (an explicit `Box()`, a `const`, an implicit `super()`): the
// implicit default constructor of a class that declares none, a constructor with no body (`Box();`, `Tag(this.n);`), one with only
// an initializer list, the implicit forwarding constructors of a mixin application, the representation constructor of an extension
// type, and a primary constructor with no body. Factory constructors are not in this group (a redirecting factory has its
// `redirect-ctor` row, and a factory with a body is probed like any function), and a generative constructor that redirects
// (`: this(...)`) is left out too. Declared enum constructors are listed like a class's; only an enum's implicit constructor is left
// out, because the constants run it as the enum is initialized and it is never called by name from the fixture. The position of an
// entry is the one a callee id would use: the name after the dot of a named constructor, else the class name (for the implicit
// default constructor the class name in its declaration; for an extension type its name; for a primary constructor the name after the
// dot of a named one, else the type name).
//
// The calls to them are in the calls truth all the same, as rows marked "derived":"static" (DartDerivedCalls): read from the source
// with the same analyzer read as the list (`bin/bodiless_ctors.dart --calls`, no types: a name is a constructor when the fixture
// declares a type of that name with such a constructor in the list; nothing is run). Such a row can include a call in code that the
// run never reaches: the derivation reads every call in the template part of the fixture, not the calls that ran, so a row is not
// proof that the call ran. They use the callee ids of the list and the site a probed call at the same syntax has (checked against
// every probed constructor call of the fixtures): a creation expression (`Box()`, `new Box()`, `const Cst(1)`, `Box.named()`,
// `Pair<int>.of()`, `.new()`, a dot shorthand with a typed variable or a declared return type) is at the type name after `new`,
// `const` or type arguments, else at the name after the dot of a named constructor, else at the type name, and a dot shorthand at its
// period; an explicit `super(...)` or `this(...)` of an initializer list is at the keyword or at the name after the dot; an enum
// constant is at its name, or at the name after the dot of `b.named(2)`; the implicit `super()` of a constructor, of a class that
// declares none and of each forwarding constructor of a mixin application is a `super-ctor` row (`site` and `stmt` the constructor's
// name in its declaration, or the class name); a creation of a redirecting factory whose target is in the list is a `redirect-ctor`
// row. Only the template part of a fixture is read, not its value-flow variants (the run never calls them). What the derivation
// cannot say: a call through a tear-off (`Box.new`) is placed where the function value is called, which a read of the source cannot
// tell, so a tear-off of a constructor in the list gets no row (none of the fixtures has one; the script reports it on stderr).
// `take-truth -lang dart` writes the list and adds the derived rows to the calls file of the fixture, and the Dart job's diff of
// truth/dart fails when they are stale.
const BodilessCtorsFile = "_bodiless_ctors.json"

// DartBodilessCtors makes the list for the fixtures under root. It is not part of Take (the Rust inputs hash reads take.go);
// `harness take-truth -lang dart` writes it after the take.
func DartBodilessCtors(root string) ([]byte, error) {
	out, err := runBodilessScript(root, BodilessCtorsFile)
	if err != nil {
		return nil, err
	}
	var rows []map[string]any
	if err := json.Unmarshal(out, &rows); err != nil {
		return nil, fmt.Errorf("%s: %w", BodilessCtorsFile, err)
	}
	return out, nil
}

func runBodilessScript(root, what string, flags ...string) ([]byte, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	args := append([]string{"run", "bin/bodiless_ctors.dart"}, flags...)
	cmd := exec.Command("dart", append(args, filepath.Join(abs, "fixtures", "dart"))...)
	cmd.Dir = filepath.Join(abs, "grammar", "dart")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s (run `dart pub get` in grammar/dart first): %w\n%s", what, err, stderr.String())
	}
	return stdout.Bytes(), nil
}

// DerivedStatic is the value of the `derived` field of a calls row that is read from the source and not observed by running (§3).
// The calls of the combos trees also have DerivedSite (the site of a listener, §3); CheckDerived checks the fixtures tree, where static
// is the only value.
const DerivedStatic = "static"

// DartDerivedCalls derives, for each fixture under root, the calls to the constructors of BodilessCtorsFile from the source
// (grammar/dart/bin/bodiless_ctors.dart --calls; nothing is run). It returns the canonical lines of the calls file, sorted, each with
// `"derived":"static"`, by fixture.
func DartDerivedCalls(root string) (map[string][]string, error) {
	out, err := runBodilessScript(root, "derive the calls to the constructors without a body", "--calls")
	if err != nil {
		return nil, err
	}
	var rows []map[string]any
	if err := json.Unmarshal(out, &rows); err != nil {
		return nil, fmt.Errorf("derived calls: %w", err)
	}
	by := map[string][]string{}
	for _, r := range rows {
		id, _ := r["fixture"].(string)
		r["derived"] = DerivedStatic
		b, err := Canon(r)
		if err != nil {
			return nil, err
		}
		by[id] = append(by[id], string(b))
	}
	for _, l := range by {
		sort.Strings(l)
	}
	return by, nil
}

// CheckDerived fails when a line of a calls file has a `derived` field with another value than "static".
func CheckDerived(name string, calls []byte) error {
	for i, l := range strings.Split(string(calls), "\n") {
		if !strings.Contains(l, `"derived"`) {
			continue
		}
		var r struct {
			Derived *string `json:"derived"`
		}
		if err := json.Unmarshal([]byte(l), &r); err != nil {
			return fmt.Errorf("%s:%d: %w", name, i+1, err)
		}
		if r.Derived != nil && *r.Derived != DerivedStatic {
			return fmt.Errorf("%s:%d: derived is %q, the only value of the fixtures tree is %q", name, i+1, *r.Derived, DerivedStatic)
		}
	}
	return nil
}

// MergeDerivedCalls puts the derived rows into the calls files of the take (name -> content), after taking out the derived rows
// they already hold (a fixture left as committed has them), so that the result does not depend on which fixtures were taken.
// The lines of a file stay sorted, as callLines writes them.
func MergeDerivedCalls(files map[string][]byte, derived map[string][]string) error {
	for name, b := range files {
		id, ok := strings.CutSuffix(name, ".calls.jsonl")
		if !ok {
			continue
		}
		if err := CheckDerived(name, b); err != nil {
			return err
		}
		var lines []string
		for _, l := range strings.SplitAfter(string(b), "\n") {
			if l != "" && !strings.Contains(l, `"derived":"`+DerivedStatic+`"`) {
				lines = append(lines, l)
			}
		}
		lines = append(lines, derived[id]...)
		sort.Strings(lines)
		files[name] = []byte(strings.Join(slices.Compact(lines), ""))
	}
	return nil
}

// G17, Dart: a fixture of combos/dart/xmod/fixtures/<id> is two packages, app/ (fixture.dart, main.dart) and lib/ (xmod_lib, whose files
// are below lib/lib/). The pubspecs are what a user would run `dart pub get` on; the take needs no pub get: it writes the
// package_config.json that such a run would write (app, xmod_lib and the runtime package), in a temporary copy of the two packages.
// A frame in package:xmod_lib/<f> is the file lib/lib/<f> of the fixture (the driver's `packageRoots`), so the sites and callees of
// the rows are paths below <id>.

// dartXmodExtras lists the .dart files of an xmod fixture besides app/fixture.dart and the driver app/main.dart, as paths below <id>.
func dartXmodExtras(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if rel, e := filepath.Rel(dir, p); err == nil && e == nil && !d.IsDir() && strings.HasSuffix(rel, ".dart") && rel != "app/fixture.dart" && rel != "app/main.dart" {
			out = append(out, filepath.ToSlash(rel))
		}
		return err
	})
	return out, err
}

// dartXmodBuild compiles the fixture: the committed driver, the wrapped app/fixture.dart (wrapped) and the wrapped other files (extra,
// by path below <id>) stand in <tmp>/<id>.xmod/<id>, with the package config of the three packages.
func dartXmodBuild(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	fx := filepath.Join(tmp, id+".xmod", id)
	main, err := os.ReadFile(filepath.Join(root, "combos", "dart", "xmod", "fixtures", id, "app", "main.dart"))
	if err != nil {
		return "", err
	}
	files := map[string][]byte{"app/main.dart": main, "app/fixture.dart": wrapped}
	for rel, b := range extra {
		files[rel] = b
	}
	for rel, b := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(fx, rel)), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(fx, rel), b, 0o644); err != nil {
			return "", err
		}
	}
	abs, err := filepath.Abs(filepath.Join(root, "harness", "rt", "dart"))
	if err != nil {
		return "", err
	}
	lv := strings.Join(strings.SplitN(strings.TrimPrefix(gen.DartSDK, "^"), ".", 3)[:2], ".")
	pkg := func(name, rootURI string) string {
		return fmt.Sprintf(`{"name":%q,"rootUri":%q,"packageUri":"lib/","languageVersion":%q}`, name, rootURI, lv)
	}
	// the URIs of a package config are relative to the file's directory (app/.dart_tool)
	cfg := `{"configVersion":2,"packages":[` + strings.Join([]string{
		pkg("xmod_app", "../"), pkg("xmod_lib", "../../lib"),
		pkg("rivus_bench_rt", (&url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}).String()), // escaped: a path with a space stays a URI
	}, ",") + `]}`
	if err := os.MkdirAll(filepath.Join(fx, "app", ".dart_tool"), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(fx, "app", ".dart_tool", "package_config.json"), []byte(cfg), 0o644); err != nil {
		return "", err
	}
	return dartCompile(filepath.Join(tmp, id+".dill"), filepath.Join(fx, "app", "main.dart"))
}
