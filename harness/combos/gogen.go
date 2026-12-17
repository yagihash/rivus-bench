package combos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// The Go generator of the combos set: combos/go/fixtures/<id>/{fixture.go,main.go,combo.json}. A fixture has,
// for every representative (E, I, C of reps.json) and every context that has a template, one variant function: the row's body, with
// the slot of the source replaced by the context's parameter, inside the context's shape. combo.json is the generator's record of the
// variants and of the position of each marker, which take-truth reads (harness/truth.ComboVariant); no position is typed.

// ParamName is the name the body reads in place of the slot that held source(). It is not a short name, so that no body declares it.
const ParamName = "ctxSrc"

// roles are the representatives, in the order of the variants.
var roles = []string{"E", "I", "C"}

// comboVariant is harness/truth.ComboVariant (the record is read by that package; this one does not import it).
type comboVariant struct {
	Func string     `json:"func"`
	Base string     `json:"base"`
	Ctx  string     `json:"ctx"`
	Sink string     `json:"sink"`
	Hops []comboHop `json:"hops"`
}

type comboHop struct {
	Edge   string `json:"edge"`
	Site   string `json:"site"`
	Callee string `json:"callee,omitempty"`
}

// TemplateContexts lists the contexts of the language that have a template, in the order of Contexts.
func TemplateContexts(root, lang string) []string {
	var out []string
	for _, c := range BaseContexts(lang) { // the xmod, async and dyn contexts have trees of their own
		if c.NA != "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, "templates", lang, "combos", c.Name+".tmpl")); err == nil {
			out = append(out, c.Name)
		}
	}
	return out
}

// GenerateFixtures writes combos/<lang>/fixtures from the representatives of reps.json and the context templates. Only Go has them
// so far; a language with no template writes nothing. The cells of templates/<lang>/combos/na.json (`<fixture>@<ctx>`) are skipped.
func GenerateFixtures(root, lang string) error {
	if lang == "rust" {
		return GenerateRustFixtures(root)
	}
	return generateGoFixtures(root, lang, argDir(root, lang))
}

// goDir is one direction of the Go generator: the argument direction (G13) or the return direction (G14), chosen once from -dir.
type goDir struct {
	intOnly    bool                                               // the string representatives are dropped
	rewrite    bool                                               // the body is rewritten to return the sink's value (RewriteBody)
	callerSink bool                                               // the sink is in the caller: its line is found in the placed text
	ctxs       []string                                           // the contexts that have a template
	out        string                                             // the output set under combos/<lang>
	set        string                                             // the same as the import path of the fixtures, <lang>[/return]/fixtures
	load       func(root, lang, ctx string) (*Template, error)    // the template loader
	na         func(root, lang string) (map[string]string, error) // the fixtures that are n/a as a whole, by id
	hopOrder   map[string][]string                                // the order of the hops by context; nil keeps the text order
	xmod       bool                                               // G17: two modules, app/ and lib/ (goXmodDir)
	isWork     bool                                               // the go.work direction (xworkDir's)
	cells      map[string]string                                  // G18: the n/a and todo cells of the async tree, `<fixture>@<ctx>` or `<ctx>`
	suffix     string                                             // G18: the fixture directory is <id><suffix> ("--ret": the return direction of the async tree, which shares its directory)
	work       *goDir                                             // xmod only: the go.work form of the E representatives (xworkDir); nil for it
	pick       map[string]string                                  // G23: only these fixtures, each with its E representative and its control (no I)
	xpick      map[string]string                                  // ER-X: the fixtures that have the picked xmod contexts (IsXmodPicked), each with its E representative and its control
}

// genUnit is one fixture directory of a generator run: its name, its direction, its representatives and its contexts.
type genUnit struct {
	name string
	d    goDir
	reps map[string]Rep
	use  []string
}

func argDir(root, lang string) goDir {
	return goDir{ctxs: TemplateContexts(root, lang), out: filepath.Join("combos", lang), set: lang + "/fixtures", load: LoadTemplate,
		na: func(string, string) (map[string]string, error) { return map[string]string{}, nil }}
}

// The module paths of an xmod fixture. They have no dot: a `replace` joins them to the directories, nothing is fetched.
const (
	goXmodApp = "xmodapp"
	goXmodLib = "xmodlib"
)

// xmodDir is the G17 direction: the argument direction with the callee in another module. The template (templates/go/combos/xmod/
// xmod.tmpl) is the one of `pkg` with another name; the generator puts fixture.go and main.go into app/ and the file of the package
// into lib/, and writes the two go.mod files. A fixture whose `pkg` or `xmod` cell is n/a (na.json) has no fixture: xmod does not widen the reps.
func goXmodDir(root, lang string) goDir {
	ctxs := []string{}
	if _, err := os.Stat(goXmodTemplate(root, lang)); err == nil {
		ctxs = append(ctxs, "xmod")
		for _, c := range XmodPickedContexts(lang) {
			if _, err := os.Stat(filepath.Join(root, "templates", lang, "combos", "xmod", c+".tmpl")); err == nil {
				ctxs = append(ctxs, c)
			}
		}
	}
	xpick, _ := XmodFixtures(root, lang) // a bad file is reported by the generator, which reads it again
	w := goDir{isWork: true, ctxs: []string{"xwork"}, out: filepath.Join("combos", lang, "xmod"), set: lang + "/xmod/fixtures", xmod: true,
		load: func(root, lang, _ string) (*Template, error) {
			return loadTemplate(filepath.Join(root, "templates", lang, "combos", "xmod", "xwork.tmpl"), "xwork")
		}}
	return goDir{ctxs: ctxs, out: filepath.Join("combos", lang, "xmod"), set: lang + "/xmod/fixtures", xmod: true, work: &w, xpick: xpick,
		load: func(root, lang, c string) (*Template, error) {
			if IsXmodPicked(c) {
				return loadTemplate(filepath.Join(root, "templates", lang, "combos", "xmod", c+".tmpl"), c)
			}
			return loadTemplate(goXmodTemplate(root, lang), "xmod")
		},
		na: func(root, lang string) (map[string]string, error) {
			out := map[string]string{}
			for _, f := range []struct{ file, ctx string }{{"na", "pkg"}, {filepath.Join("xmod", "na"), "xmod"}} {
				m, err := readReasons(root, lang, f.file)
				if err != nil {
					return nil, err
				}
				for k, v := range m {
					if id, ok := strings.CutSuffix(k, "@"+f.ctx); ok {
						out[id] = v
					}
				}
			}
			return out, nil
		}}
}

func goXmodTemplate(root, lang string) string {
	return filepath.Join(root, "templates", lang, "combos", "xmod", "xmod.tmpl")
}

// goXmodName is the path of a file of the fixture in the xmod tree: the file of the package is in lib/, the others in app/.
func goXmodName(f string) string {
	if strings.Contains(f, "/") {
		return "lib/" + f
	}
	return "app/" + f
}

// goXmodGoMod is the go.mod of the module named mod: it requires the runtime (the root module) and, for the app, the lib, through
// `replace` to relative paths (replace false: none, the go.work of the fixture joins them) (the fixture is at combos/go/xmod/fixtures/<id>). There is no go.sum: a replaced module needs none.
func goXmodGoMod(goVersion, mod string, withLib, replace bool) []byte {
	const root = "github.com/yagihash/rivus-bench"
	req, rep := "\t"+root+" v0.0.0\n", "\t"+root+" => ../../../../../..\n"
	if withLib {
		req += "\t" + goXmodLib + " v0.0.0\n"
		rep += "\t" + goXmodLib + " => ../lib\n"
	}
	text := "module " + mod + "\n\ngo " + goVersion + "\n\nrequire (\n" + req + ")\n"
	if replace { // the go.work form has none: the workspace joins the modules
		text += "\nreplace (\n" + rep + ")\n"
	}
	return []byte(text)
}

var goVersionLine = regexp.MustCompile(`(?m)^go\s+(\S+)\s*$`)

func retDir(root, lang string) goDir {
	return goDir{intOnly: true, rewrite: true, callerSink: true, ctxs: retTemplateContexts(root, lang), out: filepath.Join("combos", lang, "return"), set: lang + "/return/fixtures",
		load: LoadRetTemplate, hopOrder: retHopOrder,
		na: func(root, lang string) (map[string]string, error) {
			return readReasons(root, lang, filepath.Join("ret", "na"))
		}}
}

// generateGoFixtures is GenerateFixtures for Go; the return direction writes combos/go/return/fixtures from templates/go/combos/ret:
// int representatives only, the body rewritten to return the sink's value, the sink in the caller.
func generateGoFixtures(root, lang string, d goDir) error {
	ctxs := d.ctxs
	if lang != "go" || len(ctxs) == 0 {
		return nil
	}
	reps, err := readAllReps(root, lang)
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
	retNA, err := d.na(root, lang)
	if err != nil {
		return err
	}
	na, err := readReasons(root, lang, "na")
	if err != nil {
		return err
	}
	tmpls := map[string]*Template{}
	for _, c := range ctxs {
		if tmpls[c], err = d.load(root, lang, c); err != nil {
			return err
		}
	}
	if d.work != nil {
		if tmpls["xwork"], err = d.work.load(root, lang, "xwork"); err != nil {
			return err
		}
	}
	ms, err := table.LoadMeaningDir(filepath.Join(root, "templates", lang, "meaning"))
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
	driver, err := os.ReadFile(filepath.Join(root, "harness", "gen", "driver.tmpl"))
	if err != nil {
		return err
	}
	goVer := ""
	if d.xmod {
		mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
		if err != nil {
			return err
		}
		if mm := goVersionLine.FindSubmatch(mod); mm != nil {
			goVer = string(mm[1])
		} else {
			return fmt.Errorf("go.mod has no go line")
		}
	}
	out := filepath.Join(root, d.out, "fixtures")
	var ids []string
	for id := range reps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var errs []string
	want := map[string]bool{}
	for _, id := range ids {
		m, ok := meaning[id]
		if !ok {
			errs = append(errs, id+": no meaning table")
			continue
		}
		var use []string
		for _, c := range ctxs {
			if IsXmodPicked(c) && d.xpick[id] == "" {
				continue // the picked contexts are for the picked fixtures only
			}
			if na[id+"@"+c] == "" && retNA[id] == "" && d.cells[id+"@"+c] == "" && d.cells[c] == "" {
				use = append(use, c)
			}
		}
		if len(use) == 0 {
			continue // every cell of the fixture is n/a: no fixture
		}
		units := []genUnit{{id, d, reps[id], use}}
		if w := d.work; w != nil { // the go.work form: the E representatives only, in a sibling directory <id>@xwork
			er := map[string]Rep{}
			for typ, r := range reps[id] {
				if r.E != "" {
					er[typ] = Rep{E: r.E}
				}
			}
			if len(er) > 0 && na[id+"@"+w.ctxs[0]] == "" && retNA[id] == "" {
				units = append(units, genUnit{id + "@" + w.ctxs[0], *w, er, w.ctxs})
			}
		}
		for _, u := range units {
			files, err := fixtureFiles(lang, id+d.suffix, m, u.reps, u.use, tmpls, driver, u.d)
			if err != nil {
				errs = append(errs, u.name+": "+err.Error())
				continue
			}
			if u.d.xmod {
				files["app/go.mod"], files["lib/go.mod"] = goXmodGoMod(goVer, goXmodApp, true, !u.d.isWork), goXmodGoMod(goVer, goXmodLib, false, !u.d.isWork)
				if u.d.isWork {
					files["go.work"] = []byte("go " + goVer + "\n\nuse (\n\t./app\n\t./lib\n\t../../../../..\n)\n")
				}
			}
			want[u.name+d.suffix] = true
			dir := filepath.Join(out, u.name+d.suffix)
			if err := os.RemoveAll(dir); err != nil {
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

// readAllReps reads the recorded representatives of every type of the language (int, and string where reps-string.json exists),
// by fixture id and type.
func readAllReps(root, lang string) (map[string]map[string]Rep, error) {
	out := map[string]map[string]Rep{}
	for _, typ := range []string{table.TypeInt, table.TypeString} {
		rs, err := ReadOf(root, lang, typ)
		if err != nil {
			return nil, err
		}
		for id, r := range rs {
			if out[id] == nil {
				out[id] = map[string]Rep{}
			}
			out[id][typ] = r
		}
	}
	return out, nil
}

// bodyFill is the entry's line with the slots filled for a variant of value type val and sink type sink: the source slot is the
// parameter, the sink slot the sink function of its type, the other slots the constant 10*(i+1) of their position (as harness/gen
// does; a string constant `"c10"` outside the int slots), {V} the variant's name.
func bodyFill(m table.Meaning, l, name, from, param, val, sink string) string {
	zero, mark := "0", "-5"
	if val == table.TypeString {
		zero, mark = `""`, `"mark"`
	}
	l = strings.NewReplacer("{TYPE}", val, "{ZERO}", zero, "{MARK}", mark).Replace(l)
	for i, s := range m.Slots {
		v := strconv.Itoa(10 * (i + 1))
		if val == table.TypeString && !table.IntSlot(m, s) {
			v = `"c` + v + `"`
		}
		if s == from {
			v = param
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

var sinkAny = regexp.MustCompile(`\bsink(String)?\(`)

var sinkCall = regexp.MustCompile(`\bsink\(`)

// sinkFn and sourceFn are the runtime ends of a value type.
func sinkFn(typ string) string {
	if typ == table.TypeString {
		return "sinkString"
	}
	return "sink"
}

func sourceFn(typ string) string {
	if typ == table.TypeString {
		return "sourceString"
	}
	return "source"
}

// repVariant is one variant of a fixture: its role (E, I, C), its base flow or control, the slot of its source, the K of its names
// (the role, with an S before it for a string, so that the helpers of an int and a string variant differ), and the types of the
// source, of the value and of the sink.
type repVariant struct{ role, base, from, k, src, val, sink string }

func fixtureFiles(lang, id string, m table.Meaning, repsOf map[string]Rep, ctxs []string, tmpls map[string]*Template, driver []byte, d goDir) (map[string][]byte, error) {
	if m.FreshProcess {
		return nil, fmt.Errorf("a fresh_process row is not in the combos set")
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
	hasString := false
	for _, typ := range []string{table.TypeInt, table.TypeString} {
		rep, ok := repsOf[typ]
		if !ok {
			continue
		}
		k := ""
		if typ == table.TypeString {
			k = "S"
		}
		for _, r := range []struct{ role, id string }{{"E", rep.E}, {"I", rep.I}, {"C", rep.C}} {
			if r.id == "" {
				continue
			}
			var rv repVariant
			if c, ok := ctrls[r.id]; r.role == "C" && ok && c.Value == typ {
				rv = repVariant{r.role, r.id, m.Control, k + r.role, table.ControlSource(m, c), c.Value, c.Sink}
			} else if f, ok := flows[r.id]; r.role != "C" && ok && table.FlowType(f) == typ {
				rv = repVariant{r.role, r.id, f.From, k + r.role, table.FlowType(f), table.ValueType(f), table.SinkType(f)}
			} else {
				return nil, fmt.Errorf("representative %s is not a %s flow or control", r.id, typ)
			}
			if typ == table.TypeInt && (rv.val != table.TypeInt || rv.sink != table.TypeInt) {
				return nil, fmt.Errorf("representative %s is not an int flow with an int sink", r.id)
			}
			hasString = hasString || rv.src == table.TypeString || rv.sink == table.TypeString
			reps = append(reps, rv)
		}
	}
	driver, err := patchDriver(driver, hasString)
	if err != nil {
		return nil, err
	}
	// the text of each file: "" is fixture.go, the others are the files of a context that has its own (carrier.go, carrier/carrier.go)
	fl := map[string][]string{}
	emitTo := func(f, s string) { fl[f] = append(fl[f], strings.Split(s, "\n")...) }
	emit := func(s string) { emitTo("", s) }
	trim := func(f string) {
		for len(fl[f]) > 0 && fl[f][len(fl[f])-1] == "" {
			fl[f] = fl[f][:len(fl[f])-1]
		}
	}
	pkgDecls := false // the declarations of the row are written into carrier/carrier.go (once)
	var shared []string
	if len(m.Decls) > 0 && !table.PerVariantDecls(m) {
		for _, l := range m.Decls {
			shared = append(shared, bodyFill(m, l, "", "", ParamName, table.Controls(m)[0].Value, table.Controls(m)[0].Sink))
		}
	}
	// The header is written last (it needs the imports of the text); the positions are in the text after the header, so the text is
	// built first with line numbers relative to it and shifted by the header's length.
	var variants []comboVariant
	var names []string
	type pos struct {
		file      string // "" is fixture.go
		line, col int
	}
	type pendingVariant struct {
		v        comboVariant
		sink     pos
		hops     []pos
		callees  []string
		calleePs []pos
	}
	var pend []pendingVariant
	if len(shared) > 0 {
		emit(strings.Join(shared, "\n"))
		emit("")
	}
	for _, picked := range []bool{false, true} { // the picked xmod contexts come after every other variant of the fixture: no position of an old row moves
		for _, rv := range reps {
			for _, c := range ctxs {
				if IsXmodPicked(c) != picked || IsXmodPicked(c) && rv.role == "I" { // E and its control only
					continue
				}
				fn := table.FuncName(rv.base)
				if rv.role == "C" {
					fn = ctrls[rv.base].Name
				}
				fn += "__" + strings.NewReplacer("-", "_", "+", "_").Replace(c) // a context name may have a hyphen (G22) or a plus (G23)
				var body []string
				sinkIdx := -1
				for _, l := range m.Body {
					l = bodyFill(m, l, fn, rv.from, ParamName, rv.val, rv.sink)
					if sinkAny.MatchString(l) {
						if sinkIdx >= 0 {
							return nil, fmt.Errorf("%s: two sink calls in the body", fn)
						}
						sinkIdx = len(body)
					}
					body = append(body, l)
				}
				if sinkIdx < 0 {
					return nil, fmt.Errorf("%s: no sink call in the body", fn)
				}
				if Assigns(body, ParamName) {
					return nil, fmt.Errorf("%s: the body assigns to the parameter", fn)
				}
				vars := map[string]string{"TYPE": rv.src, "SOURCE": sourceFn(rv.src), "PARAM": ParamName, "K": rv.k, "FUNC": fn}
				if d.pick != nil { // G23: the helpers of a pair are its own, as the contexts' are: ctxCallE of call+closure, ctxCallE of call+iface
					vars["K"] += nestK(c)
				}
				decl := ""
				if d.rewrite {
					rw, err := RewriteBody(lang, body)
					if err != nil {
						return nil, fmt.Errorf("%s: %w", fn, err)
					}
					if rw.Form == FormX {
						return nil, fmt.Errorf("%s: the sink is in a nested item (form X)", fn)
					}
					body, decl, vars["RET"] = rw.Body, rw.Decl, rw.Ret
				}
				p, err := tmpls[c].Place(vars, body, decl)
				if err != nil {
					return nil, err
				}
				if d.hopOrder != nil {
					p.sortHops(d.hopOrder[c])
				}
				// the template's `//file: <path>` lines cut it into the files its parts go to
				fileOf, local, blocks := []string{}, []int{}, map[string][]string{}
				cur := ""
				for _, l := range p.Lines {
					if f, ok := strings.CutPrefix(l, "//file: "); ok {
						cur = f
						fileOf, local = append(fileOf, cur), append(local, -1) // the marker line is in no file; the indexes stay those of p.Lines
						continue
					}
					fileOf, local = append(fileOf, cur), append(local, len(blocks[cur]))
					blocks[cur] = append(blocks[cur], l)
				}
				// the declarations of the row are in the file of the body: carrier/carrier.go has its own copy for a package of its own
				inPkg := blocks["carrier/carrier.go"] != nil
				if len(m.Decls) > 0 && table.PerVariantDecls(m) {
					var ds []string
					for _, l := range m.Decls {
						ds = append(ds, bodyFill(m, l, fn, rv.from, ParamName, rv.val, rv.sink))
					}
					if inPkg {
						emitTo("carrier/carrier.go", strings.Join(ds, "\n"))
						emitTo("carrier/carrier.go", "")
					} else {
						emit(strings.Join(ds, "\n"))
						emit("")
					}
				} else if inPkg && len(shared) > 0 && !pkgDecls {
					pkgDecls = true
					emitTo("carrier/carrier.go", strings.Join(shared, "\n"))
					emitTo("carrier/carrier.go", "")
				}
				base := map[string]int{} // the lines of this block start at index base[file] of the file
				for f, b := range blocks {
					base[f] = len(fl[f])
					fl[f] = append(fl[f], b...)
				}
				// a position of the placed text (1-based line in p.Lines) in the file it lands in
				at := func(line, col int) pos {
					return pos{fileOf[line-1], base[fileOf[line-1]] + local[line-1] + 1, col}
				}
				for f := range blocks {
					trim(f)
					emitTo(f, "")
				}
				sl := p.BodyLine + sinkIdx
				if d.callerSink { // the sink is in the caller: the one line of the placed text that calls it
					sl = -1
					for i, l := range p.Lines {
						if sinkAny.MatchString(l) {
							if sl >= 0 {
								return nil, fmt.Errorf("%s: two sink calls in the placed text", fn)
							}
							sl = i
						}
					}
					if sl < 0 {
						return nil, fmt.Errorf("%s: no sink call in the template %s", fn, c)
					}
				}
				sf := fileOf[sl]
				col := sinkAny.FindStringIndex(fl[sf][base[sf]+local[sl]])[0] + 1
				pv := pendingVariant{v: comboVariant{Func: fn, Base: rv.base, Ctx: c}, sink: pos{sf, base[sf] + local[sl] + 1, col}}
				for _, h := range p.Hops {
					pv.v.Hops = append(pv.v.Hops, comboHop{Edge: h.Name})
					pv.hops = append(pv.hops, at(h.Line, h.Col))
					callee := ""
					if h.Callee != "" {
						d, ok := p.CalleeAt[h.Callee]
						if !ok {
							return nil, fmt.Errorf("%s: hop %s names the undefined callee %q", c, h.Name, h.Callee)
						}
						callee = d.Callee
						pv.calleePs = append(pv.calleePs, at(d.Line, d.Col))
					} else {
						pv.calleePs = append(pv.calleePs, pos{})
					}
					pv.callees = append(pv.callees, callee)
				}
				pend = append(pend, pv)
				names = append(names, fn)
			}
		}
	}
	const rtImport = "\trt \"github.com/yagihash/rivus-bench/harness/rt/go\"\n"
	// the files other than fixture.go: the head (package clause and imports) of each, and the position of its text
	heads := map[string]int{}
	extraText := map[string]string{}
	var extraNames []string
	for f := range fl {
		if f != "" {
			extraNames = append(extraNames, f)
		}
	}
	sort.Strings(extraNames)
	rn := func(f string) string { return f } // the name of a file in the fixture's tree
	prefix := "github.com/yagihash/rivus-bench/combos/" + d.set + "/" + id + "/"
	if d.xmod {
		rn, prefix = goXmodName, goXmodLib+"/"
	}
	pkgImport, err := pkgImportsAt(prefix, extraNames)
	if err != nil {
		return nil, err
	}
	for _, f := range extraNames {
		t := strings.TrimRight(strings.Join(fl[f], "\n"), "\n") + "\n"
		pkg := "main"
		if d := filepath.Dir(f); d != "." {
			pkg = filepath.Base(d)
		}
		hd := "package " + pkg + "\n\nimport (\n"
		std, err := stdImports(t)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for _, i := range std {
			hd += "\t" + strconv.Quote(i) + "\n"
		}
		hd += rtImport + ")\n\n"
		heads[f], extraText[f] = strings.Count(hd, "\n"), hd+t
	}
	text := strings.Join(fl[""], "\n")
	text = strings.TrimRight(text, "\n") + "\n"
	imports, err := stdImports(text)
	if err != nil {
		return nil, fmt.Errorf("fixture.go: %w", err)
	}
	var h strings.Builder
	h.WriteString("package main\n\nimport (\n")
	for _, i := range imports {
		h.WriteString("\t" + strconv.Quote(i) + "\n")
	}
	if len(imports) > 0 {
		h.WriteString("\n")
	}
	h.WriteString(rtImport + pkgImport + ")\n\nfunc fixture() {\n\trt.T(1)\n}\n\n" + gen.FlowMarker + "\n\n")
	heads[""] = strings.Count(h.String(), "\n")
	site := func(p pos) string {
		f := p.file
		if f == "" {
			f = "fixture.go"
		}
		return rn(f) + ":" + strconv.Itoa(heads[p.file]+p.line) + ":" + strconv.Itoa(p.col)
	}
	for _, pv := range pend {
		v := pv.v
		v.Sink = site(pv.sink)
		for i := range v.Hops {
			v.Hops[i].Site = site(pv.hops[i])
			if pv.callees[i] != "" {
				v.Hops[i].Callee = site(pv.calleePs[i]) + " " + pv.callees[i]
			}
		}
		variants = append(variants, v)
	}
	var m2 strings.Builder
	m2.WriteString("var flowVariants = map[string]func(){\n")
	for _, n := range names {
		m2.WriteString("\t\"" + n + "\": " + n + ",\n")
	}
	m2.WriteString("}\n")
	full := []byte(h.String() + text + "\n" + m2.String())
	if problems := gen.Check(full); len(problems) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	probed, perrs := gen.InsertProbesIn(rn("fixture.go"), full)
	if len(perrs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(perrs, "\n"))
	}
	rec, err := json.MarshalIndent(map[string]any{"variants": variants}, "", " ")
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{"fixture.go": probed, "main.go": driver, "combo.json": append(rec, '\n')}
	// the other files are probed as fixture.go is, with their own path in the callee ids; the sink of a package of its own is
	// declared after the probing (it is the runtime's, not a function of the fixture, so it is no callee)
	for _, f := range extraNames {
		var others [][]byte
		if filepath.Dir(f) == "." {
			others = [][]byte{full} // a file of package main is type-checked with fixture.go: it uses the names that fixture.go declares
		}
		pr, perrs := gen.InsertProbesIn(rn(f), []byte(extraText[f]), others...)
		if len(perrs) > 0 {
			return nil, fmt.Errorf("%s: %s", f, strings.Join(perrs, "\n"))
		}
		if filepath.Dir(f) != "." {
			pr = append(pr, []byte("\nfunc sink(v int) { rt.Sink(v) }\nfunc sinkString(v string) { rt.SinkString(v) }\n")...)
		}
		out[f] = pr
	}
	if len(extraNames) > 0 {
		var q []string
		for _, f := range extraNames {
			q = append(q, strconv.Quote(rn(f)))
		}
		out["main.go"] = append(append([]byte{}, driver...), []byte("\n// the other files of the fixture are fixture files for the call probe\nvar _ = rt.SetExtraFiles("+strings.Join(q, ", ")+")\n")...)
	}
	if d.xmod { // app/ and lib/
		moved := map[string][]byte{}
		for f, b := range out {
			if f != "combo.json" {
				f = goXmodName(f)
			}
			moved[f] = b
		}
		out = moved
	}
	return out, nil
}

// stdImports lists the standard packages the text uses by a qualified name that nothing in the file declares.
func stdImports(text string) ([]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "fixture.go", "package main\n"+text, 0)
	if err != nil {
		return nil, fmt.Errorf("cannot find the standard imports: %w", err)
	}
	declared := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Obj != nil {
			declared[id.Name] = true
		}
		return true
	})
	std := map[string]string{"fmt": "fmt", "errors": "errors", "sort": "sort", "slices": "slices", "maps": "maps", "strings": "strings", "strconv": "strconv",
		"time": "time", "sync": "sync", "atomic": "sync/atomic", "runtime": "runtime", "os": "os", "math": "math", "unsafe": "unsafe", "reflect": "reflect",
		"bytes": "bytes", "context": "context", "unicode": "unicode", "io": "io", "bufio": "bufio", "utf8": "unicode/utf8", "iter": "iter", "cmp": "cmp"}
	seen := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := s.X.(*ast.Ident); ok && std[id.Name] != "" && id.Obj == nil {
				seen[std[id.Name]] = true
			}
		}
		return true
	})
	var out []string
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

// patchDriver makes the driver run the flow variants of the fixture; it fails when the driver no longer has the call to patch. With
// str it also offers the string ends and prints the string traces, as harness/gen does for a fixture with a string variant.
func patchDriver(driver []byte, str bool) ([]byte, error) {
	const from = "rt.RunFlows(nil, ss)"
	if !bytes.Contains(driver, []byte(from)) {
		return nil, fmt.Errorf("driver.tmpl has no %q to patch", from)
	}
	driver = bytes.Replace(driver, []byte(from), []byte("rt.RunFlows(flowVariants, ss)"), 1)
	if !str {
		return driver, nil
	}
	const out = `map[string]any{"flows": o}`
	if !bytes.Contains(driver, []byte(out)) {
		return nil, fmt.Errorf("driver.tmpl has no %q to patch", out)
	}
	driver = bytes.Replace(driver, []byte(out), []byte(`map[string]any{"flows": o, "strings": rt.StringFlows()}`), 1)
	return append(driver, []byte("\n// sourceString and sinkString are the ends of the string variants (rt.SourceString, rt.SinkString).\nfunc sourceString() string { return rt.SourceString() }\nfunc sinkString(v string) { rt.SinkString(v) }\n")...), nil
}

// pkgImportsIn is the import lines of the subpackages that the files (paths relative to the fixture directory) are in, one for each
// directory. Two directories with one base name would give one package name twice: that is an error. set is the fixtures under
// combos/: <lang>/fixtures, or <lang>/return/fixtures.
func pkgImportsIn(set, id string, files []string) (string, error) {
	return pkgImportsAt("github.com/yagihash/rivus-bench/combos/"+set+"/"+id+"/", files)
}

// pkgImportsAt is pkgImportsIn with the import path of the fixture's directory given (it ends in a slash).
func pkgImportsAt(prefix string, files []string) (string, error) {
	base := map[string]string{}
	var dirs []string
	for _, f := range files {
		d := filepath.Dir(f)
		if d == "." {
			continue
		}
		if prev, ok := base[filepath.Base(d)]; ok {
			if prev == d {
				continue
			}
			return "", fmt.Errorf("the subpackages %s and %s have the same name", prev, d)
		}
		base[filepath.Base(d)] = d
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	var b strings.Builder
	for _, d := range dirs {
		b.WriteString("\t" + filepath.Base(d) + " " + strconv.Quote(prefix+d) + "\n")
	}
	return b.String(), nil
}

// nestK is the part of the helpers' names that tells the nest contexts apart: call+closure is CallClosure.
func nestK(pair string) string {
	var b strings.Builder
	for _, c := range strings.FieldsFunc(pair, func(r rune) bool { return r == '+' || r == '-' }) { // a try context has hyphens: try-rethrow is TryRethrow
		if c != "" { // a pair such as `call+` has no name to capitalise
			b.WriteString(strings.ToUpper(c[:1]) + c[1:])
		}
	}
	return b.String()
}
