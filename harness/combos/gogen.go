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
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// The Go generator of the combos set (docs/G13-PLAN.md §2): combos/go/fixtures/<id>/{fixture.go,main.go,combo.json}. A fixture has,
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
	for _, c := range Contexts(lang) {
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
	ctxs := TemplateContexts(root, lang)
	if lang != "go" || len(ctxs) == 0 {
		return nil
	}
	reps, err := Read(root, lang)
	if err != nil {
		return err
	}
	na := map[string]string{}
	if data, err := os.ReadFile(filepath.Join(root, "templates", lang, "combos", "na.json")); err == nil {
		if err := json.Unmarshal(data, &na); err != nil {
			return err
		}
	}
	tmpls := map[string]*Template{}
	for _, c := range ctxs {
		if tmpls[c], err = LoadTemplate(root, lang, c); err != nil {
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
	if driver, err = patchDriver(driver); err != nil {
		return err
	}
	out := filepath.Join(root, "combos", lang, "fixtures")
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
			if na[id+"@"+c] == "" {
				use = append(use, c)
			}
		}
		if len(use) == 0 {
			continue // every cell of the fixture is n/a: no fixture
		}
		files, err := fixtureFiles(lang, id, m, reps[id], use, tmpls, driver)
		if err != nil {
			errs = append(errs, id+": "+err.Error())
			continue
		}
		want[id] = true
		dir := filepath.Join(out, id)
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
			if e.IsDir() && !want[e.Name()] && !strings.HasPrefix(e.Name(), ".") {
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

// bodyFill is the entry's line with the slots filled for an int variant: the source slot is the parameter, the sink slot `sink`, the
// other slots the constant 10*(i+1) of their position (as harness/gen does), {V} the variant's name.
func bodyFill(m table.Meaning, l, name, from, param string) string {
	l = strings.NewReplacer("{TYPE}", "int", "{ZERO}", "0", "{MARK}", "-5").Replace(l)
	for i, s := range m.Slots {
		v := strconv.Itoa(10 * (i + 1))
		if s == from {
			v = param
		} else if s == "SINK" {
			v = "sink"
		}
		l = strings.ReplaceAll(l, "{"+s+"}", v)
	}
	return strings.ReplaceAll(l, "{V}", name)
}

type repVariant struct{ role, base, from string }

func fixtureFiles(lang, id string, m table.Meaning, rep Rep, ctxs []string, tmpls map[string]*Template, driver []byte) (map[string][]byte, error) {
	if m.FreshProcess {
		return nil, fmt.Errorf("a fresh_process row is not in the combos set")
	}
	flows := map[string]table.Flow{}
	for _, f := range m.Flows {
		flows[f.ID] = f
	}
	var reps []repVariant
	for _, r := range []struct{ role, id string }{{"E", rep.E}, {"I", rep.I}, {"C", rep.C}} {
		if r.id == "" {
			continue
		}
		if r.role == "C" {
			reps = append(reps, repVariant{r.role, r.id, m.Control})
		} else if f, ok := flows[r.id]; ok && table.FlowType(f) == table.TypeInt && table.SinkType(f) == table.TypeInt {
			reps = append(reps, repVariant{r.role, r.id, f.From})
		} else {
			return nil, fmt.Errorf("representative %s is not an int flow with an int sink", r.id)
		}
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
			shared = append(shared, bodyFill(m, l, "", "", ParamName))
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
	for _, rv := range reps {
		for _, c := range ctxs {
			fn := table.FuncName(rv.base)
			if rv.role == "C" {
				fn = table.CtrlName
			}
			fn += "__" + c
			var body []string
			sinkIdx := -1
			for _, l := range m.Body {
				l = bodyFill(m, l, fn, rv.from, ParamName)
				if strings.Contains(l, "sink(") {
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
			p, err := tmpls[c].Place(map[string]string{"TYPE": "int", "PARAM": ParamName, "K": rv.role, "FUNC": fn}, body, "")
			if err != nil {
				return nil, err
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
					ds = append(ds, bodyFill(m, l, fn, rv.from, ParamName))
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
			sf := fileOf[sl]
			col := strings.Index(fl[sf][base[sf]+local[sl]], "sink(") + 1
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
	pkgImport, err := pkgImports(lang, id, extraNames)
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
		return f + ":" + strconv.Itoa(heads[p.file]+p.line) + ":" + strconv.Itoa(p.col)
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
	probed, perrs := gen.InsertProbes(full)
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
			others = [][]byte{full}
		}
		pr, perrs := gen.InsertProbesIn(f, []byte(extraText[f]), others...)
		if len(perrs) > 0 {
			return nil, fmt.Errorf("%s: %s", f, strings.Join(perrs, "\n"))
		}
		if filepath.Dir(f) != "." {
			pr = append(pr, []byte("\nfunc sink(v int) { rt.Sink(v) }\n")...)
		}
		out[f] = pr
	}
	if len(extraNames) > 0 {
		var q []string
		for _, f := range extraNames {
			q = append(q, strconv.Quote(f))
		}
		out["main.go"] = append(append([]byte{}, driver...), []byte("\n// the other files of the fixture are fixture files for the call probe\nvar _ = rt.SetExtraFiles("+strings.Join(q, ", ")+")\n")...)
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

// patchDriver makes the driver run the flow variants of the fixture; it fails when the driver no longer has the call to patch.
func patchDriver(driver []byte) ([]byte, error) {
	const from = "rt.RunFlows(nil, ss)"
	if !bytes.Contains(driver, []byte(from)) {
		return nil, fmt.Errorf("driver.tmpl has no %q to patch", from)
	}
	return bytes.Replace(driver, []byte(from), []byte("rt.RunFlows(flowVariants, ss)"), 1), nil
}

// pkgImports is the import lines of the subpackages that the files (paths relative to the fixture directory) are in, one for each
// directory. Two directories with one base name would give one package name twice: that is an error.
func pkgImports(lang, id string, files []string) (string, error) {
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
			return "", fmt.Errorf("%s: the subpackages %s and %s have the same name", id, prev, d)
		}
		base[filepath.Base(d)] = d
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	var b strings.Builder
	for _, d := range dirs {
		b.WriteString("\t" + filepath.Base(d) + " " + strconv.Quote("github.com/yagihash/rivus-bench/combos/"+lang+"/fixtures/"+id+"/"+d) + "\n")
	}
	return b.String(), nil
}
