package combos

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// The Dart generator of the combos set: combos/dart/fixtures/<id>/{fixture.dart,main.dart,combo.json}. For every
// representative (E, I, C of reps.json) and every context that has a template, a fixture has one variant function: the row's body, with
// the slot of the source replaced by the context's parameter, inside the context's shape. combo.json records the variants and the
// position of each marker, which take-truth reads (harness/truth.ComboVariant); no position is typed.

const dartParam = "ctxSrc" // the name the body reads in place of the slot that held source()

var dartRoles = []string{"E", "I", "C"}

type dartHop struct {
	Edge   string `json:"edge"`
	Site   string `json:"site"`
	Callee string `json:"callee,omitempty"`
}

type dartVariant struct {
	Func string    `json:"func"`
	Base string    `json:"base"`
	Ctx  string    `json:"ctx"`
	Sink string    `json:"sink"`
	Hops []dartHop `json:"hops"`
}

// dartNA reads templates/dart/combos/na.json: {"<ctx>": reason} for a whole context, {"<fixture>@<ctx>": reason} for one cell.
func dartNA(root string) (map[string]string, error) { return readReasons(root, "dart", "na") }

// dartTodo reads templates/dart/combos/todo.json: {"<fixture>": reason}, the fixtures that take-truth cannot take today. They get no
// fixture and no n/a cell, so they are `todo` in the coverage.
func dartTodo(root string) (map[string]string, error) { return readReasons(root, "dart", "todo") }

// dartDir is one direction of the Dart generator (the argument direction by argDartDir, the return one by retDartDir): what differs by direction.
type dartDir struct {
	ctxs       []string                                        // the contexts that have a template and are not n/a as a whole
	na         map[string]string                               // templates/dart/combos/na.json: whole contexts and `<fixture>@<ctx>` cells
	todo       map[string]string                               // the fixtures that take-truth cannot take yet, by id
	out        string                                          // the output set under the root
	load       func(root, lang, ctx string) (*Template, error) // the template loader
	intOnly    bool                                            // the string representatives are dropped
	rewrite    bool                                            // the body is rewritten to return the sink's value (RewriteBody)
	callerSink bool                                            // the sink is in the caller: its line is found in the placed text
	hopOrder   map[string][]string                             // the order of the hops by context; nil keeps the text order
	xmod       bool                                            // G17: the fixture is two packages, app/ and lib/ (xmod.go)
	onceLoop   bool                                            // G18: the `await for` of a template runs its body once (a stream of one element), so the d() count does not multiply it
	suffix     string                                          // G18: the fixture directory is <id><suffix> ("--ret": the return direction of the async tree, which shares its directory)
	imports    string                                          // G18: import lines that fixture.dart has besides the runtime's (dart:async for StreamSubscription)
	pick       map[string]string                               // G23: only these fixtures, each with its E representative and its control (no I)
}

// retDartDir is the return direction: combos/dart/return/fixtures from templates/dart/combos/ret. The n/a cells of the argument
// direction stay n/a; Dart has no form X, so no ret/na.json.
func retDartDir(root string) (dartDir, error) {
	na, err := dartNA(root)
	if err != nil {
		return dartDir{}, err
	}
	todo, err := dartTodo(root)
	if err != nil {
		return dartDir{}, err
	}
	var ctxs []string
	for _, c := range retTemplateContexts(root, "dart") {
		if na[c] == "" {
			ctxs = append(ctxs, c)
		}
	}
	return dartDir{ctxs: ctxs, na: na, todo: todo, out: filepath.Join("combos", "dart", "return", "fixtures"), load: LoadRetTemplate, intOnly: true, rewrite: true, callerSink: true, hopOrder: retHopOrder}, nil
}

// argDartDir is the argument direction: combos/dart/fixtures from templates/dart/combos.
func argDartDir(root string) (dartDir, error) {
	na, err := dartNA(root)
	if err != nil {
		return dartDir{}, err
	}
	todo, err := dartTodo(root)
	if err != nil {
		return dartDir{}, err
	}
	return dartDir{ctxs: DartContexts(root, na), na: na, todo: todo, out: filepath.Join("combos", "dart", "fixtures"), load: LoadTemplate}, nil
}

// DartContexts lists the contexts of Dart that have a template and are not n/a as a whole, in the order of Contexts.
func DartContexts(root string, na map[string]string) []string {
	var out []string
	for _, c := range Contexts("dart") {
		if _, err := os.Stat(filepath.Join(root, "templates", "dart", "combos", c.Name+".tmpl")); c.NA == "" && na[c.Name] == "" && err == nil {
			out = append(out, c.Name)
		}
	}
	return out
}

// Meta is combos/<lang>/_meta.json: the toolchain record of truth/<lang>/_meta.json (meta) and the contexts the set has.
func Meta(root, lang string, meta []byte) (map[string]any, error) {
	if lang == "dart" {
		return DartMeta(root, meta)
	}
	var m map[string]any
	if err := json.Unmarshal(meta, &m); err != nil {
		return nil, err
	}
	m["contexts"] = TemplateContexts(root, lang)
	return m, nil
}

// DartMeta is combos/dart/_meta.json: the toolchain record of truth/dart/_meta.json (meta) and the contexts the set has.
func DartMeta(root string, meta []byte) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(meta, &m); err != nil {
		return nil, err
	}
	na, err := dartNA(root)
	if err != nil {
		return nil, err
	}
	m["contexts"] = DartContexts(root, na)
	return m, nil
}

// GenerateDartFixtures writes combos/dart/fixtures from reps.json and the templates in templates/dart/combos. A cell of na.json is
// skipped; a fixture whose cells are all n/a has no fixture.
func GenerateDartFixtures(root string) error {
	d, err := argDartDir(root)
	if err != nil {
		return err
	}
	return generateDartFixtures(root, d)
}

// generateDartFixtures writes the set of one direction d (its contexts, templates and output directory) from reps.json and the
// meaning tables.
func generateDartFixtures(root string, d dartDir) error {
	ctxs, na, todo := d.ctxs, d.na, d.todo
	tmpls := map[string]*Template{}
	for _, c := range ctxs {
		var err error
		if tmpls[c], err = d.load(root, "dart", c); err != nil {
			return err
		}
	}
	if len(ctxs) == 0 {
		return nil
	}
	reps, err := readAllReps(root, "dart")
	if err != nil {
		return err
	}
	if d.intOnly {
		for id := range reps {
			delete(reps[id], table.TypeString)
		}
	}
	if d.pick != nil {
		for id := range reps {
			if _, ok := d.pick[id]; !ok {
				delete(reps, id)
				continue
			}
			for typ, r := range reps[id] {
				reps[id][typ] = Rep{E: r.E, C: r.C}
			}
		}
	}
	ms, err := table.LoadMeaningDir(filepath.Join(root, "templates", "dart", "meaning"))
	if err != nil {
		return err
	}
	meaning := map[string]table.Meaning{}
	for _, m := range ms {
		kind, variant, _ := strings.Cut(m.Row, "#")
		if variant == "" {
			variant = "-"
		}
		meaning[gen.ID(table.Row{Kind: kind, Variant: variant})] = m
	}
	driver, err := os.ReadFile(filepath.Join(root, "harness", "gen", "driver_dart.tmpl"))
	if err != nil {
		return err
	}
	driver = []byte(strings.Replace(string(driver), "runDriver(args, fixture)", "runDriver(args, fixture, flows: flowVariants)", 1))
	out := filepath.Join(root, d.out)
	var ids, errs []string
	for id := range reps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	want := map[string]bool{}
	for _, id := range ids {
		m, ok := meaning[id]
		if !ok {
			errs = append(errs, id+": no meaning table")
			continue
		}
		if todo[id] != "" {
			continue // not taken yet: no fixture, and no n/a cell, so the coverage shows it as todo
		}
		var use []string
		for _, c := range ctxs {
			if na[id+"@"+c] == "" {
				use = append(use, c)
			}
		}
		if len(use) == 0 {
			continue
		}
		files, err := dartFixtureFiles(m, reps[id], use, tmpls, driver, d)
		if err != nil {
			errs = append(errs, id+": "+err.Error())
			continue
		}
		want[id+d.suffix] = true
		dir := filepath.Join(out, id+d.suffix)
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for name, data := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				return err
			}
		}
	}
	if ents, err := os.ReadDir(out); err == nil {
		for _, e := range ents {
			if e.IsDir() && !want[e.Name()] && !strings.HasPrefix(e.Name(), ".") && strings.HasSuffix(e.Name(), asyncRetSuffix) == (d.suffix != "") { // the other direction of a shared directory is not ours
				if err := os.RemoveAll(filepath.Join(out, e.Name())); err != nil {
					return err
				}
			}
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return nil
}

// dartFill is the entry's line with the slots filled for an int variant: the source slot is the parameter, the sink slot `sink`, the
// other slots the constant 10*(i+1) of their position (as harness/gen does), {V} the variant's name.
func dartFill(m table.Meaning, l, name, from, val, sink string) string {
	zero, mark := "0", "-5"
	if val == table.TypeString {
		zero, mark = `""`, `"mark"`
	}
	l = strings.NewReplacer("{TYPE}", dartType(val), "{ZERO}", zero, "{MARK}", mark).Replace(l)
	for i, s := range m.Slots {
		v := strconv.Itoa(10 * (i + 1))
		if val == table.TypeString && !table.IntSlot(m, s) {
			v = `"c` + v + `"`
		}
		if s == from {
			v = dartParam
		} else if s == "SINK" {
			v = sinkFn(sink)
		}
		l = strings.ReplaceAll(l, "{"+s+"}", v)
	}
	l = strings.ReplaceAll(l, "{V}", name)
	if sink == table.TypeString { // a body that writes `sink(` itself gets the string sink too
		l = sinkCall.ReplaceAllString(l, "sinkString(")
	}
	return l
}

// onceLoopRe is the `await for` line of an async template: it is a loop for the d() count of CheckDart (K times), but it runs once, over
// a stream of the one value; the count reads it as a plain block. Only the text check is affected: the take counts the decisions of the
// real runs.
var onceLoopRe = regexp.MustCompile(`(?m)^(\s*)await for \(.*\) \{$`)

var dartForInCallRe = regexp.MustCompile(`^(\s*)for \((final|var) (\w+) in (\w+)\((.*)\)\) \{$`)

// dartIterableDeclRe finds every `Iterable<T> name(` of a declaration text.
var dartIterableDeclRe = regexp.MustCompile(`Iterable<([\w<>?, ]+)> (\w+)\(`)

// dartHoistForIn binds the iterable of a `for (final x in f(a)) {` line to a typed local first. The static resolver reads a site that
// starts with `f(` as the call of an SDK function (std-callback), not as the iterable of a for-in loop (sync-star-iterate). The local's
// element type is the one the meaning declares for f (`Iterable<T> f(` in decls, the entry's lines with {TYPE} filled); a line whose
// callee has no such declaration is an error (it would stay a std-callback site unnoticed). n is the number of for-in lines hoisted before in this body: it makes the name fresh.
func dartHoistForIn(l, decls string, n int) ([]string, error) {
	m := dartForInCallRe.FindStringSubmatch(l)
	if m == nil {
		return []string{l}, nil
	}
	var d []string
	for _, c := range dartIterableDeclRe.FindAllStringSubmatch(decls, -1) {
		if c[2] == m[4] {
			d = c
			break
		}
	}
	if d == nil {
		return nil, fmt.Errorf("for-in over %s(...): the meaning declares no `Iterable<T> %s(`, so the site would be read as std-callback: %q", m[4], m[4], l)
	}
	name := "ctxIt"
	if n > 0 {
		name += strconv.Itoa(n + 1)
	}
	return []string{m[1] + "final Iterable<" + d[1] + "> " + name + " = " + m[4] + "(" + m[5] + ");", m[1] + "for (" + m[2] + " " + m[3] + " in " + name + ") {"}, nil
}

// dartType is the Dart name of a value type.
func dartType(typ string) string {
	if typ == table.TypeString {
		return "String"
	}
	return typ
}

var dartSinkRe = sinkAny

// dartPos is a position in one file of the fixture: file "" is fixture.dart; line and column are 1-based in the lines of that file as
// the generator collects them (before the header the file gets).
type dartPos struct {
	file      string
	line, col int
}

type dartPending struct {
	v       dartVariant
	sink    dartPos
	hops    []dartPos
	callees []dartPos
}

const dartFileSep = "<<file:"

// dartTemplateFiles lists the other files a context's template writes: a line `<<file:NAME>>` starts the text of the file NAME (a path
// below the fixture's directory) and the text before the first one is fixture.dart's.
func dartTemplateFiles(t *Template) []string {
	var out []string
	for _, l := range strings.Split(t.Text, "\n") {
		if strings.HasPrefix(l, dartFileSep) {
			out = append(out, strings.TrimSuffix(strings.TrimPrefix(l, dartFileSep), ">>"))
		}
	}
	return out
}

// dartPart tells whether a file is a part of fixture.dart's library; the other files are libraries of their own.
func dartPart(name string) bool { return strings.HasSuffix(name, ".part.dart") }

func dartHeader(name string) string {
	if dartPart(name) {
		return "part of 'fixture.dart';\n\n"
	}
	return "import 'package:rivus_bench_rt/rt.dart';\n\n"
}

func dartFixtureFiles(m table.Meaning, repsOf map[string]Rep, ctxs []string, tmpls map[string]*Template, driver []byte, d dartDir) (map[string][]byte, error) {
	if m.FreshProcess {
		return nil, fmt.Errorf("a fresh_process row is not in the combos set (add its cells to templates/dart/combos/na.json)")
	}
	flows := map[string]table.Flow{}
	for _, f := range m.Flows {
		flows[f.ID] = f
	}
	ctrls := map[string]table.Control{}
	for _, c := range table.Controls(m) {
		ctrls[c.ID] = c
	}
	var reps []repVariant
	for _, typ := range []string{table.TypeInt, table.TypeString} {
		rep, ok := repsOf[typ]
		if !ok {
			continue
		}
		k := ""
		if typ == table.TypeString {
			k = "S"
		}
		for i, id := range []string{rep.E, rep.I, rep.C} {
			if id == "" {
				continue
			}
			var rv repVariant
			if c, ok := ctrls[id]; dartRoles[i] == "C" && ok && c.Value == typ {
				rv = repVariant{"C", id, m.Control, k + "C", table.ControlSource(m, c), c.Value, c.Sink}
			} else if f, ok := flows[id]; dartRoles[i] != "C" && ok && table.FlowType(f) == typ {
				rv = repVariant{dartRoles[i], id, f.From, k + dartRoles[i], table.FlowType(f), table.ValueType(f), table.SinkType(f)}
			} else {
				return nil, fmt.Errorf("representative %s is not a %s flow or control", id, typ)
			}
			if typ == table.TypeInt && (rv.val != table.TypeInt || rv.sink != table.TypeInt) {
				return nil, fmt.Errorf("representative %s is not an int flow with an int sink", id)
			}
			reps = append(reps, rv)
		}
	}
	var lines []string
	emit := func(s string) { lines = append(lines, strings.Split(s, "\n")...) }
	shared := ""
	if len(m.Decls) > 0 && !table.PerVariantDecls(m) {
		var ds []string
		for _, l := range m.Decls {
			ds = append(ds, dartFill(m, l, "", "", table.Controls(m)[0].Value, table.Controls(m)[0].Sink))
		}
		shared = strings.Join(ds, "\n")
		emit(shared)
		emit("")
	}
	// the other files of the fixture, by name: their lines (a library also has the declarations the body needs, as it cannot see
	// fixture.dart's)
	exLines := map[string][]string{}
	var exNames []string
	exFor := func(name string) {
		if _, ok := exLines[name]; ok {
			return
		}
		exNames = append(exNames, name)
		var l []string
		if !dartPart(name) && shared != "" {
			l = append(strings.Split(shared, "\n"), "")
		}
		exLines[name] = l
	}
	for _, c := range ctxs {
		for _, f := range dartTemplateFiles(tmpls[c]) {
			exFor(f)
		}
	}
	sort.Strings(exNames)
	rtype, async, await := "void", "", ""
	if m.Async {
		rtype, async, await = "Future<void>", " async", "await "
	}
	// the return direction: {FTYPE} is the caller's type, {RTYPE} the callee's result type (int, or Future<int> for an async row)
	ftype, resType := rtype, "int"
	if m.Async {
		resType = "Future<int>"
	}
	var pend []dartPending
	var names []string
	var pieces [][]string // per variant, the text of each piece of its template, for the checks
	// The mixin context (G23) comes in a second pass, after the variants of every other context, so that the lines of the older variants
	// do not move: the pass over the representatives is run twice, and each pass takes its own contexts.
	for pass, rv := range append(slices.Clone(reps), reps...) {
		for _, c := range ctxs {
			if (c == "mixin") != (pass >= len(reps)) {
				continue
			}
			fn := table.FuncName(rv.base)
			if rv.role == "C" {
				fn = ctrls[rv.base].Name
			}
			fn += "__" + strings.NewReplacer("-", "_", "+", "_").Replace(c) // a context name may have a hyphen (G22) or a plus (G23)
			var declLines []string
			for _, l := range append(append([]string{}, m.Decls...), m.Body...) {
				declLines = append(declLines, dartFill(m, l, fn, rv.from, rv.val, rv.sink))
			}
			declText := strings.Join(declLines, "\n")
			var body []string
			hoisted := 0
			sinkIdx := -1
			for _, l := range m.Body {
				l = dartFill(m, l, fn, rv.from, rv.val, rv.sink)
				if dartSinkRe.MatchString(l) {
					if sinkIdx >= 0 {
						return nil, fmt.Errorf("%s: two sink calls in the body", fn)
					}
					sinkIdx = len(body)
				}
				h, err := dartHoistForIn(l, declText, hoisted)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", fn, err)
				}
				hoisted += len(h) - 1
				body = append(body, h...)
			}
			if sinkIdx < 0 {
				return nil, fmt.Errorf("%s: no sink call in the body", fn)
			}
			if Assigns(body, dartParam) {
				return nil, fmt.Errorf("%s: the body assigns to the parameter", fn)
			}
			vars := map[string]string{"TYPE": dartType(rv.src), "SOURCE": sourceFn(rv.src), "ZERO": map[bool]string{true: `""`, false: "0"}[rv.src == table.TypeString], "PARAM": dartParam, "K": rv.k, "FUNC": fn,
				"RET": rtype, "ASYNC": async, "AWAIT": await}
			if d.pick != nil { // G23: the helpers of a pair are its own, as the contexts' are
				vars["K"] += nestK(c)
			}
			decl := ""
			if d.rewrite {
				rw, err := RewriteBody("dart", body)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", fn, err)
				}
				body, decl = rw.Body, rw.Decl
				vars["RET"], vars["FTYPE"], vars["RTYPE"], vars["ETYPE"] = rw.Ret, ftype, resType, strings.Replace(resType, "int", "List<int>", 1)
			}
			p, err := tmpls[c].Place(vars, body, decl)
			if err != nil {
				return nil, err
			}
			if d.hopOrder != nil {
				p.sortHops(d.hopOrder[c])
			}
			// the template's pieces: fixture.dart's, then one per `<<file:NAME>>` line
			pf := dartTemplateFiles(tmpls[c])
			var secStart []int // the index in p.Lines of the first line of each piece
			secName := []string{""}
			secStart = append(secStart, 0)
			for i, l := range p.Lines {
				if strings.HasPrefix(l, dartFileSep) {
					secName = append(secName, pf[len(secName)-1])
					secStart = append(secStart, i+1)
				}
			}
			secEnd := func(k int) int {
				if k+1 < len(secStart) {
					return secStart[k+1] - 1
				}
				return len(p.Lines)
			}
			sec := func(idx int) int { // the piece of the line at the 0-based index idx
				k := 0
				for j := range secStart {
					if idx >= secStart[j] {
						k = j
					}
				}
				return k
			}
			// the lines each piece starts at in its file, when it is appended below
			// per-variant decls go to the last piece when every piece is a library (a library cannot see fixture.dart's); with a part
			// file among the pieces they stay in fixture.dart, which the part sees
			lib := len(secName) > 1
			for _, n := range secName[1:] {
				lib = lib && !dartPart(n)
			}
			if len(m.Decls) > 0 && table.PerVariantDecls(m) {
				var ds []string
				for _, l := range m.Decls {
					ds = append(ds, dartFill(m, l, fn, rv.from, rv.val, rv.sink))
				}
				d := strings.Join(ds, "\n")
				if lib {
					exLines[secName[len(secName)-1]] = append(exLines[secName[len(secName)-1]], append(strings.Split(d, "\n"), "")...)
				} else {
					emit(d)
					emit("")
				}
			}
			start := len(lines)
			offs := make([]int, len(secName)) // lines of the piece's file before the piece
			for k := range secName {
				seg := p.Lines[secStart[k]:secEnd(k)]
				for k > 0 && len(seg) > 0 && seg[len(seg)-1] == "" {
					seg = seg[:len(seg)-1]
				}
				if k == 0 {
					offs[k] = len(lines)
					lines = append(lines, seg...)
					for len(lines) > 0 && lines[len(lines)-1] == "" {
						lines = lines[:len(lines)-1]
					}
					pieces = append(pieces, []string{strings.Join(lines[start:], "\n")})
					continue
				}
				offs[k] = len(exLines[secName[k]])
				exLines[secName[k]] = append(exLines[secName[k]], seg...)
				pieces[len(pieces)-1] = append(pieces[len(pieces)-1], strings.Join(seg, "\n"))
				exLines[secName[k]] = append(exLines[secName[k]], "")
			}
			emit("")
			pos := func(idx int) dartPos { // the position of the 0-based line idx of p.Lines
				k := sec(idx)
				return dartPos{secName[k], offs[k] + idx - secStart[k] + 1, 0}
			}
			si := p.BodyLine + sinkIdx
			if d.callerSink { // the sink is in the caller: the one line of the placed text that calls it
				si = -1
				for i, l := range p.Lines {
					if dartSinkRe.MatchString(l) {
						if si >= 0 {
							return nil, fmt.Errorf("%s: two sink calls in the placed text", fn)
						}
						si = i
					}
				}
				if si < 0 {
					return nil, fmt.Errorf("%s: no sink call in the template %s", fn, c)
				}
			}
			sp := pos(si)
			sp.col = dartSinkRe.FindStringIndex(p.Lines[si])[0] + 1
			pv := dartPending{v: dartVariant{Func: fn, Base: rv.base, Ctx: c}, sink: sp}
			for _, h := range p.Hops {
				pv.v.Hops = append(pv.v.Hops, dartHop{Edge: h.Name})
				hp := pos(h.Line - 1)
				hp.col = h.Col
				pv.hops = append(pv.hops, hp)
				if h.Callee == "" {
					pv.callees = append(pv.callees, dartPos{})
					continue
				}
				d, ok := p.CalleeAt[h.Callee]
				if !ok {
					return nil, fmt.Errorf("%s: hop %s names the undefined callee %q", c, h.Name, h.Callee)
				}
				pv.v.Hops[len(pv.v.Hops)-1].Callee = d.Callee
				dp := pos(d.Line - 1)
				dp.col = d.Col
				pv.callees = append(pv.callees, dp)
			}
			pend = append(pend, pv)
			names = append(names, fn)
		}
	}
	appFile, mainFile := "fixture.dart", "main.dart"
	if d.xmod {
		appFile, mainFile = xmodApp+appFile, xmodApp+mainFile
	}
	imports, parts := d.imports, ""
	for _, f := range exNames {
		switch {
		case dartPart(f):
			parts += "part '" + f + "';\n"
		case d.xmod:
			if !strings.HasPrefix(f, xmodLibDir) {
				return nil, fmt.Errorf("the xmod template writes %s, which is not below %s", f, xmodLibDir)
			}
			imports += "import 'package:" + xmodLibPkg + "/" + strings.TrimPrefix(f, xmodLibDir) + "' as carrier;\n"
		default:
			imports += "import '" + f + "' as carrier;\n"
		}
	}
	if parts != "" {
		parts = "\n" + parts
	}
	head := "import 'package:rivus_bench_rt/rt.dart';\n" + imports + parts + "\nvoid fixture() {\n  @@PROBE fixture|fixture@@\n  t(1);\n}\n\n" + gen.FlowMarker + "\n\n"
	skip := strings.Count(head, "\n")
	skips := map[string]int{"": skip}
	for _, f := range exNames {
		skips[f] = strings.Count(dartHeader(f), "\n")
	}
	site := func(p dartPos) string {
		n := p.file
		if n == "" {
			n = appFile
		}
		return n + ":" + strconv.Itoa(skips[p.file]+p.line) + ":" + strconv.Itoa(p.col)
	}
	var variants []dartVariant
	for _, pv := range pend {
		v := pv.v
		v.Sink = site(pv.sink)
		for i := range v.Hops {
			v.Hops[i].Site = site(pv.hops[i])
			if v.Hops[i].Callee != "" {
				v.Hops[i].Callee = site(pv.callees[i]) + " " + v.Hops[i].Callee
			}
		}
		variants = append(variants, v)
	}
	var mp []string
	for _, n := range names {
		mp = append(mp, "'"+n+"': "+n)
	}
	full := head + strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n\nfinal Map<String, dynamic Function()> flowVariants = {" + strings.Join(mp, ", ") + "};\n"
	problems := gen.CheckDart([]byte(head))
	once := d.onceLoop
	for i, ps := range pieces {
		d := 0
		for _, b := range ps {
			if once {
				b = onceLoopRe.ReplaceAllString(b, "$1{")
			}
			for _, p := range gen.CheckDart([]byte(b)) {
				problems = append(problems, names[i]+": "+p)
			}
			n, _, _ := gen.CountDart([]byte(b))
			d += n
		}
		if d > gen.MaxDVariant {
			problems = append(problems, fmt.Sprintf("%s: %d d() sites (limit %d per variant)", names[i], d, gen.MaxDVariant))
		}
	}
	probed, perrs := gen.FillProbesFile([]byte(full), appFile)
	problems = append(append(problems, perrs...), gen.Wrapped(probed)...)
	// the runtime counts a frame of these files as a fixture frame, so a call made in one of them has its site there
	var quoted []string
	for _, f := range exNames {
		quoted = append(quoted, "'"+f+"'")
	}
	if len(quoted) > 0 {
		args := "flows: flowVariants, extraFiles: [" + strings.Join(quoted, ", ") + "]"
		if d.xmod { // the frames of the other package are package: URIs; the runtime maps them to the file's path below the fixture
			args += ", fixtureFile: '" + appFile + "', packageRoots: {'package:" + xmodLibPkg + "/': '" + xmodLibDir + "'}"
		}
		driver = []byte(strings.Replace(string(driver), "flows: flowVariants", args, 1))
	}
	out := map[string][]byte{appFile: probed, mainFile: driver}
	if d.xmod {
		out[xmodApp+"pubspec.yaml"], out["lib/pubspec.yaml"] = xmodPubspec("xmod_app", xmodLibPkg+": {path: ../lib}"), xmodPubspec(xmodLibPkg, "")
	}
	for _, f := range exNames {
		src := dartHeader(f) + strings.TrimRight(strings.Join(exLines[f], "\n"), "\n") + "\n"
		pr, errs := gen.FillProbesFile([]byte(src), f)
		problems = append(append(problems, errs...), gen.Wrapped(pr)...)
		out[f] = pr
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	rec, err := json.MarshalIndent(map[string]any{"variants": variants}, "", " ")
	if err != nil {
		return nil, err
	}
	out["combo.json"] = append(rec, '\n')
	return out, nil
}
