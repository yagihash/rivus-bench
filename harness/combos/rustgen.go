package combos

import (
	"bytes"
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

// The Rust generator of the combos set: combos/rust/fixtures/<id>/{fixture.rs,main.rs,Cargo.toml,combo.json}. A
// fixture has, for every representative (E, I, C of reps.json) and every context that has a template, one variant function: the row's
// body, with the slot of the source replaced by the context's parameter, inside the context's shape. combo.json records the variants and
// the position of every marker; take-truth reads it (harness/truth.ComboVariant), no position is typed.

// RustParam is the name the body reads in place of the slot that held source().
const RustParam = "ctx_src"

var rustRoles = []struct{ role, k string }{{"E", "e"}, {"I", "i"}, {"C", "c"}}

// rustDir is one direction of the Rust generator (the argument direction today; G14 adds the return one): what differs by direction,
// built once by argRustDir.
type rustDir struct {
	ctxs     []string                                        // the contexts that have a template
	na       map[string]string                               // templates/rust/combos/na.json: `<fixture>@<ctx>` cells
	naString map[string]string                               // na-string.json: the fixtures whose string variants the language cannot build (E0382: a String moved in a loop)
	todo     map[string]string                               // todo.json: the fixtures (and `<fixture>@<ctx>` cells) the generator or harness cannot take today; no fixture, no n/a cell
	out      string                                          // the output set under the root
	load     func(root, lang, ctx string) (*Template, error) // the template loader
	moduleOf map[string]string                               // the other files that are modules of fixture.rs; any other file is in the crate ext
	cargo    func(id string, ext bool) []byte                // the Cargo.toml of a fixture
	extCargo string                                          // the Cargo.toml of the crate ext
	asm      string                                          // the import of asm!, for x86_64 only
	ret      bool                                            // the return direction: the sink moves to the caller; int only
	suffix   string                                          // G18: the crate is <id><suffix> ("--ret": the return direction of the async tree, which shares its directory)
	retNA    map[string]string                               // ret/na.json: the fixtures (form X) that have no return direction, by id
	xmod     bool                                            // G17: a workspace of the crates app and lib, for the E and C representatives (xmodRustDir)
	pick     map[string]string                               // G23: only these fixtures, each with its E representative and its control (no I)
	xpick    map[string]string                               // ER-X: the fixtures that have the picked xmod contexts (IsXmodPicked)
}

// rustAsmUse is the import of the `asm!` macro, which exists for x86_64 only (as the template part of the base row).
const rustAsmUse = "#[cfg(target_arch = \"x86_64\")]\nuse std::arch::asm;\n"

// argRustDir is the argument direction: combos/rust/fixtures from templates/rust/combos.
func argRustDir(root string) (rustDir, error) {
	const lang = "rust"
	d := rustDir{ctxs: TemplateContexts(root, lang), out: filepath.Join("combos", lang, "fixtures"), load: LoadTemplate,
		moduleOf: rustModuleOf, cargo: rustCargoToml, extCargo: rustExtCargoToml, asm: rustAsmUse}
	for _, r := range []struct {
		m    *map[string]string
		name string
	}{{&d.na, "na"}, {&d.naString, "na-string"}, {&d.todo, "todo"}} {
		var err error
		if *r.m, err = readReasons(root, lang, r.name); err != nil {
			return rustDir{}, err
		}
	}
	return d, nil
}

// retRustDir is the return direction: combos/rust/return/fixtures from templates/rust/combos/ret. The n/a cells of the argument
// direction stay n/a; the fixtures of ret/na.json (form X) have no return fixture.
func retRustDir(root string) (rustDir, error) {
	d, err := argRustDir(root)
	if err != nil {
		return rustDir{}, err
	}
	d.ctxs = retTemplateContexts(root, "rust")
	d.out = filepath.Join("combos", "rust", "return", "fixtures")
	d.load = LoadRetTemplate
	d.ret = true
	d.retNA, err = readReasons(root, "rust", filepath.Join("ret", "na"))
	return d, err
}

// GenerateRustFixtures writes combos/rust/fixtures from the representatives of reps.json and the context templates. The cells of
// templates/rust/combos/na.json (`<fixture>@<ctx>`: the reason) are skipped.
func GenerateRustFixtures(root string) error {
	d, err := argRustDir(root)
	if err != nil {
		return err
	}
	if err := generateRustFixtures(root, d); err != nil {
		return err
	}
	return GenerateRustXmod(root) // G17: combos/rust/xmod, when it has a template
}

func generateRustFixtures(root string, d rustDir) error {
	const lang = "rust"
	ctxs, na, naString, todo := d.ctxs, d.na, d.naString, d.todo
	if len(ctxs) == 0 {
		return nil
	}
	reps, err := readAllReps(root, lang)
	if err != nil {
		return err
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
	tmpls := map[string]*Template{}
	for _, c := range ctxs {
		if tmpls[c], err = d.load(root, lang, c); err != nil {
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
	driver, err := os.ReadFile(filepath.Join(root, "harness", "gen", "driver_rust.tmpl"))
	if err != nil {
		return err
	}
	out := filepath.Join(root, d.out)
	var ids []string
	for id := range reps {
		if d.ret {
			delete(reps[id], table.TypeString) // the return direction is int only
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var errs []string
	want := map[string]bool{}
	for _, id := range ids {
		if todo[id] != "" || d.retNA[id] != "" {
			continue
		}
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
			if na[id+"@"+c] == "" && todo[id+"@"+c] == "" {
				use = append(use, c)
			}
		}
		if len(use) == 0 {
			continue // every cell of the fixture is n/a: no fixture
		}
		files, err := rustFixtureFiles(id+d.suffix, m, withoutString(reps[id], naString[id] != ""), use, tmpls, driver, d)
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

// rustFill is the entry's line with the slots filled for a variant of value type val and sink type sink (as harness/gen does): the source
// slot is the parameter, the sink slot the sink function of its type, the other slots the constant 10*(i+1) of their position (a string
// constant is `"c10".to_string()`, a `&str` literal is not a `String`), {V} the variant's name.
func rustFill(m table.Meaning, l, name, from, param, val, sink string) string {
	zero, mark := "0", "-5"
	if val == table.TypeString {
		zero, mark = "String::new()", `"mark".to_string()`
	}
	l = strings.NewReplacer("{TYPE}", rustType(val), "{ZERO}", zero, "{MARK}", mark).Replace(l)
	for i, s := range m.Slots {
		v := strconv.Itoa(10 * (i + 1))
		if val == table.TypeString && !table.IntSlot(m, s) {
			v = `"c` + v + `".to_string()`
		}
		if s == from {
			v = param
		} else if s == "SINK" {
			v = rustSinkFn(sink)
		}
		l = strings.ReplaceAll(l, "{"+s+"}", v)
	}
	l = strings.ReplaceAll(l, "{V}", name)
	if sink == table.TypeString { // a body that writes `sink(` itself gets the string sink too
		l = sinkCall.ReplaceAllString(l, "sink_string(")
	}
	return l
}

// rustType is the Rust name of a value type.
func rustType(typ string) string {
	if typ == table.TypeString {
		return "String"
	}
	return "i64"
}

func rustZero(typ string) string {
	if typ == table.TypeString {
		return "String::new()"
	}
	return "0"
}

func rustSinkFn(typ string) string {
	if typ == table.TypeString {
		return "sink_string"
	}
	return "sink"
}

func rustSourceFn(typ string) string {
	if typ == table.TypeString {
		return "source_string"
	}
	return "source"
}

var rustSinkAny = regexp.MustCompile(`\bsink(_string)?\(`)

var rustUseRe = map[string]*regexp.Regexp{"d": regexp.MustCompile(`\bd\(\)`), "sink": regexp.MustCompile(`\bsink\(`), "source": regexp.MustCompile(`\bsource\(`),
	"sink_string": regexp.MustCompile(`\bsink_string\(`), "source_string": regexp.MustCompile(`\bsource_string\(`)}

func rustFixtureFiles(id string, m table.Meaning, repsOf map[string]Rep, ctxs []string, tmpls map[string]*Template, driver []byte, d rustDir) (map[string][]byte, error) {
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
			if id == "" || (d.xmod && rustRoles[i].role == "I") { // xmod has no I representative for Rust (SPEC §8)
				continue
			}
			role := rustRoles[i].role
			var rv repVariant
			if c, ok := ctrls[id]; role == "C" && ok && c.Value == typ {
				rv = repVariant{role, id, m.Control, k + role, table.ControlSource(m, c), c.Value, c.Sink}
			} else if f, ok := flows[id]; role != "C" && ok && table.FlowType(f) == typ {
				rv = repVariant{role, id, f.From, k + role, table.FlowType(f), table.ValueType(f), table.SinkType(f)}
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
	// The shared declarations go inside the function of each variant (items of a function body), not once at the top: a call in a shared
	// helper would otherwise be seen from every context, and a call has one context (take-truth checks it).
	var shared []string
	if len(m.Decls) > 0 && !table.PerVariantDecls(m) {
		sharedTy, err := sharedDeclType(reps)
		if err != nil {
			return nil, err
		}
		for _, l := range m.Decls {
			shared = append(shared, strings.Split(rustFill(m, l, "", "", RustParam, sharedTy.value, sharedTy.sink), "\n")...)
		}
	}
	type pos struct {
		file      string // "" for fixture.rs
		line, col int
	}
	exLines := map[string][]string{} // the other files of the fixture (carrier.rs, ext/src/lib.rs): the lines of their pieces
	type pending struct {
		v       comboVariant
		sink    pos
		hops    []pos
		callees []string
		calleeP []pos
	}
	var pend []pending
	// The static dispatch contexts (G23) come in a second pass, after the variants of every other context, so that the lines of the older
	// variants do not move: the pass over the representatives is run twice, and each pass takes its own contexts.
	for pass, rv := range append(slices.Clone(reps), reps...) {
		for _, c := range ctxs {
			if (IsStatic(c) || IsXmodPicked(c)) != (pass >= len(reps)) { // the picked xmod contexts (ER-X) come in the second pass too
				continue
			}
			fn := table.FuncName(rv.base)
			if rv.role == "C" {
				fn = ctrls[rv.base].Name
			}
			fn += "_" + strings.NewReplacer("-", "_", "+", "_").Replace(c) // a context name may have a hyphen (G22) or a plus (G23)
			var body []string
			sinkIdx := -1
			for _, l := range m.Body {
				l = rustFill(m, l, fn, rv.from, RustParam, rv.val, rv.sink)
				if rustSinkAny.MatchString(l) {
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
			if Assigns(body, RustParam) {
				return nil, fmt.Errorf("%s: the body assigns to the parameter", fn)
			}
			decl, ret := "", ""
			if d.ret { // the sink moves to the caller: the body returns its argument
				rw, err := RewriteBody("rust", body)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", fn, err)
				}
				if rw.Form == FormX {
					return nil, fmt.Errorf("%s: the sink is in a nested item (form X): add the fixture to templates/rust/combos/ret/na.json", fn)
				}
				body, decl, ret, sinkIdx = rw.Body, rw.Decl, rw.Ret, -1
			}
			body = append(append([]string{}, shared...), body...)
			sinkIdx += len(shared)
			bodyAsync := rustAsyncUse(strings.Join(append(append([]string{}, body...), ret), "\n"))
			for i := range body {
				body[i] = rustAsyncRename(fn, body[i])
			}
			vars := map[string]string{"TYPE": rustType(rv.src), "SOURCE": rustSourceFn(rv.src), "ZERO": rustZero(rv.src), "ELEM_LET": rustElemLet(rv.src), "ELEM_IDX": rustElemIdx(rv.src), "PARAM": RustParam, "K": rv.k, "k": strings.ToLower(rv.k), "FUNC": fn}
			if d.pick != nil { // G23: the helpers of a pair are its own, as the contexts' are
				vars["K"] += nestK(c)
				vars["k"] = strings.ToLower(vars["K"])
			}
			if d.ret {
				vars["RET"] = rustAsyncRename(fn, ret)
			}
			p, err := tmpls[c].Place(vars, body, decl)
			if err != nil {
				return nil, err
			}
			if d.ret {
				p.sortHops(retHopOrder[c])
			}
			// a template that writes another file has a line `<<file:NAME>>`: the lines after it are that file's piece
			sep, exName, main, piece := -1, "", p.Lines, []string(nil)
			for i, l := range p.Lines {
				if strings.HasPrefix(l, rustFileSep) {
					sep, exName = i, strings.TrimSuffix(strings.TrimPrefix(l, rustFileSep), ">>")
					main, piece = p.Lines[:i], p.Lines[i+1:]
					break
				}
			}
			for len(piece) > 0 && piece[len(piece)-1] == "" {
				piece = piece[:len(piece)-1]
			}
			block := strings.Join(append(append([]string{}, main...), piece...), "\n")
			declAsync := [2]bool{}
			if len(m.Decls) > 0 && table.PerVariantDecls(m) {
				var ds []string
				for _, l := range m.Decls {
					ds = append(ds, rustFill(m, l, fn, rv.from, RustParam, rv.val, rv.sink))
				}
				declAsync = rustAsyncUse(strings.Join(ds, "\n"))
				for i := range ds {
					ds[i] = rustAsyncRename(fn, ds[i])
				}
				if sep >= 0 { // the other file cannot see the fixture's items
					exLines[exName] = append(exLines[exName], append(strings.Split(strings.Join(ds, "\n"), "\n"), "")...)
				} else {
					emit(strings.Join(ds, "\n"))
					emit("")
				}
			}
			// the helpers go to the file that has the variant's code (the body, or the declarations of it)
			hs := rustAsyncHelpers(fn, [2]bool{bodyAsync[0] || declAsync[0], bodyAsync[1] || declAsync[1]})
			if sep >= 0 {
				exLines[exName] = append(exLines[exName], hs...)
			} else if len(hs) > 0 {
				emit(strings.Join(hs, "\n"))
			}
			for _, pr := range gen.CheckRust([]byte(block)) {
				return nil, fmt.Errorf("%s: %s", fn, pr)
			}
			if d, _, _ := gen.CountRust([]byte(block)); d > gen.MaxDVariant {
				return nil, fmt.Errorf("%s: %d d() sites (limit %d per variant)", fn, d, gen.MaxDVariant)
			}
			base, exBase := len(lines), len(exLines[exName])
			lines = append(lines, main...)
			for len(lines) > 0 && lines[len(lines)-1] == "" {
				lines = lines[:len(lines)-1]
			}
			emit("")
			if sep >= 0 {
				exLines[exName] = append(append(exLines[exName], piece...), "")
			}
			at := func(i int) pos { // the position of the 0-based line i of p.Lines
				if sep >= 0 && i > sep {
					return pos{exName, exBase + i - sep, 0}
				}
				return pos{"", base + i + 1, 0}
			}
			sl := p.BodyLine + sinkIdx
			if d.ret { // the sink is in the caller: the one line of the placed text that calls it
				sl = -1
				for i, l := range p.Lines {
					if rustSinkAny.MatchString(l) {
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
			sp := at(sl)
			sp.col = rustSinkAny.FindStringIndex(p.Lines[sl])[0] + 1
			pv := pending{v: comboVariant{Func: fn, Base: rv.base, Ctx: c}, sink: sp}
			for _, h := range p.Hops {
				pv.v.Hops = append(pv.v.Hops, comboHop{Edge: h.Name})
				hp := at(h.Line - 1)
				hp.col = h.Col
				pv.hops = append(pv.hops, hp)
				callee, cp := "", pos{}
				if h.Callee != "" {
					d, ok := p.CalleeAt[h.Callee]
					if !ok {
						return nil, fmt.Errorf("%s: hop %s names the undefined callee %q", c, h.Name, h.Callee)
					}
					callee, cp = d.Callee, at(d.Line-1)
					cp.col = d.Col
				}
				pv.callees = append(pv.callees, callee)
				pv.calleeP = append(pv.calleeP, cp)
			}
			pend = append(pend, pv)
		}
	}
	text := strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
	names := []string{}
	for _, n := range []string{"d", "sink", "sink_string", "source", "source_string"} {
		if rustUseRe[n].MatchString(text) {
			names = append(names, n)
		}
	}
	asm := ""
	if strings.Contains(text, "asm!(") { // as the template part of the base row: the macro is for x86_64 only
		asm = d.asm
	}
	var exNames []string
	for n := range exLines {
		exNames = append(exNames, n)
	}
	sort.Strings(exNames)
	mods, crate := "", false
	for _, n := range exNames {
		if mod, ok := d.moduleOf[n]; ok {
			mods += "\n#[path = \"" + n + "\"]\nmod " + mod + ";\n"
		} else {
			crate = true
		}
	}
	head := "use crate::rt::{p, t};\n" + asm + mods + "\npub fn fixture() {\n    @@PROBE fixture|fixture@@\n    t(1);\n}\n\n" + gen.FlowMarker + "\n\nuse crate::rt::{" + strings.Join(names, ", ") + "};\n\n"
	n := strings.Count(head, "\n")
	skips := map[string]int{"": n}
	exHeads := map[string]string{}
	for _, f := range exNames {
		exHeads[f] = rustExHeader(f, strings.Join(exLines[f], "\n"), d)
		skips[f] = strings.Count(exHeads[f], "\n")
	}
	site := func(p pos) string {
		f := p.file
		if f == "" {
			f = "fixture.rs"
		}
		if p.file == "" && d.xmod {
			f = xmodApp + f
		}
		return f + ":" + strconv.Itoa(skips[p.file]+p.line) + ":" + strconv.Itoa(p.col)
	}
	var variants []comboVariant
	for _, pv := range pend {
		v := pv.v
		v.Sink = site(pv.sink)
		for i := range v.Hops {
			v.Hops[i].Site = site(pv.hops[i])
			if pv.callees[i] != "" {
				v.Hops[i].Callee = site(pv.calleeP[i]) + " " + pv.callees[i]
			}
		}
		variants = append(variants, v)
	}
	full := []byte(head + text)
	probed, errs := gen.FillProbesRust(full)
	errs = append(errs, gen.WrappedRust(probed)...)
	if len(errs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	rec, err := json.MarshalIndent(map[string]any{"variants": variants}, "", " ")
	if err != nil {
		return nil, err
	}
	if crate { // the fixture's manifest depends on the runtime crate: main.rs takes the runtime from it
		if driver, err = rustCrateDriver(driver); err != nil {
			return nil, err
		}
	}
	out := map[string][]byte{"fixture.rs": probed, "main.rs": driver, "Cargo.toml": d.cargo(id, crate), "combo.json": append(rec, '\n')}
	if d.xmod {
		out["Cargo.toml"] = nil // the layout of the workspace has its own manifests
	}
	if crate {
		out["ext/Cargo.toml"] = []byte(d.extCargo)
	}
	for _, f := range exNames {
		pr, errs := gen.FillProbesRust([]byte(exHeads[f] + strings.TrimRight(strings.Join(exLines[f], "\n"), "\n") + "\n"))
		if errs = append(errs, gen.WrappedRust(pr)...); len(errs) > 0 {
			return nil, fmt.Errorf("%s: %s", f, strings.Join(errs, "\n"))
		}
		// FillProbesRust names every file fixture.rs in the positions it writes; this file's own path is its callee id
		out[f] = RenameProbeFile(pr, f)
	}
	if d.xmod {
		return xmodRustLayout(id, out)
	}
	return out, nil
}

// rustDriverModRe is the runtime as a module of the crate, as harness/gen/driver_rust.tmpl has it.
var rustDriverModRe = regexp.MustCompile(`#\[path = "[^"]*/rt\.rs"\]\n#\[allow\(dead_code\)\]\nmod rt;`)

// rustCrateDriver is the driver of a fixture whose manifest depends on the runtime crate (the one of the crate `ext`, and of xmod): it
// takes the runtime from the crate (`pub use`, so that fixture.rs finds it as `crate::rt`) in place of the module, so that the crates of
// the fixture share one runtime, compiled once, with one thread-local state.
func rustCrateDriver(driver []byte) ([]byte, error) {
	if !rustDriverModRe.Match(driver) {
		return nil, fmt.Errorf("harness/gen/driver_rust.tmpl: the lines of `mod rt;` are not there")
	}
	return rustDriverModRe.ReplaceAll(driver, []byte("pub use rivus_bench_rt::rt;")), nil
}

// RenameProbeFile (shared with programs/rusttake) names file in the probes of src: FillProbesRust writes `p("fixture.rs:<line>:<col> <name>")`, and only that string is
// rewritten (a `fixture.rs:` elsewhere in the text, in a comment or a literal, stays).
func RenameProbeFile(src []byte, file string) []byte {
	return bytes.ReplaceAll(src, []byte(`p("fixture.rs:`), []byte(`p("`+file+`:`))
}

var asyncRe = regexp.MustCompile(`\b(block_on|Yield)\b`)

// rustAsyncUse tells whether the text uses the async helpers of the template part of the base rows: block_on and Yield.
func rustAsyncUse(text string) [2]bool {
	return [2]bool{regexp.MustCompile(`\bblock_on\b`).MatchString(text), regexp.MustCompile(`\bYield\b`).MatchString(text)}
}

// rustAsyncRename gives the helpers a name of the variant's own (`<fn>_block_on`, `<fn>_Yield`): a helper called from two contexts would
// have two contexts, and take-truth checks that a call has one.
func rustAsyncRename(fn, l string) string { return asyncRe.ReplaceAllString(l, fn+"_$1") }

// rustAsyncHelpers is the executor and the future of the template part (templates/rust/async.tmpl) that a variant's code uses, as items of
// the file: a hand-written executor on the one thread (the waker does nothing), and a future that is pending on the first poll. They take no
// part in the order of anything: no thread, no wake-up.
func rustAsyncHelpers(fn string, use [2]bool) []string {
	var ls []string
	if use[0] {
		ls = append(ls,
			"fn "+fn+"_block_on<F: std::future::Future>(fut: F) -> F::Output {",
			"    @@PROBE "+fn+"_block_on|"+fn+"_block_on@@",
			"    let mut pinned = Box::pin(fut);",
			"    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());",
			"    loop {",
			"        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {",
			"            return v;",
			"        }",
			"    }",
			"}", "")
	}
	if use[1] {
		y := fn + "_Yield"
		ls = append(ls,
			"#[allow(non_camel_case_types)]",
			"struct "+y+" {",
			"    ready: bool,",
			"}", "",
			"impl std::future::Future for "+y+" {",
			"    type Output = i32;",
			"    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {",
			"        @@PROBE "+y+"_poll|poll@@",
			"        if self.ready {",
			"            return std::task::Poll::Ready(7);",
			"        }",
			"        self.ready = true;",
			"        std::task::Poll::Pending",
			"    }",
			"}", "")
	}
	return ls
}

// rustFileSep starts the piece of another file in a context template (`<<file:ext/src/lib.rs>>`); the text before it is fixture.rs's.
const rustFileSep = "<<file:"

// rustModuleOf names the module of fixture.rs that a file is (`#[path = "carrier.rs"] mod carrier_file;`); any other file is in the crate `ext`.
var rustModuleOf = map[string]string{"carrier.rs": "carrier_file"}

// rustExHeader is the imports of another file: the runtime as its own crate for ext (the one library crate of the fixture shares its state), as
// the crate's module for a file of the crate.
func rustExHeader(name, text string, d rustDir) string {
	names := []string{"p"}
	for _, n := range []string{"d", "sink", "sink_string"} {
		if rustUseRe[n].MatchString(text) {
			names = append(names, n)
		}
	}
	rt, h := "crate::rt", ""
	if _, ok := d.moduleOf[name]; !ok { // a crate of its own: the allow of the driver's `mod fixture` does not reach it
		rt, h = "rivus_bench_rt::rt", "#![allow(dead_code, unused_imports, unused_variables)]\n\npub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate\n"
	}
	h += "use " + rt + "::{" + strings.Join(names, ", ") + "};\n"
	if strings.Contains(text, "asm!(") {
		h += d.asm
	}
	return h + "\n"
}

// rustExtCargoToml is the Cargo.toml of the crate `ext` of a fixture: it depends on the runtime crate by path (the take builds the fixture in
// fixtures/rust/<id>, so the path is the one of harness/truth's testdata).
const rustExtCargoToml = `[package]
name = "ext"
version = "0.0.0"
edition = "` + gen.RustEdition + `"
publish = false

[lib]
path = "src/lib.rs"

[dependencies]
rivus-bench-rt = { path = "../../../../harness/rt/rust" }
`

// rustCargoToml is the Cargo.toml of a fixture of fixtures/rust with no crate of its own: harness/gen's manifest. With `ext`, it also has
// the `ext` crate and the `rivus-bench-rt` path dependency after it.
func rustCargoToml(id string, ext bool) []byte {
	if !ext {
		return gen.CargoToml("generate", id, nil)
	}
	return gen.CargoToml("generate", id, []string{`ext = { path = "ext" }`, `rivus-bench-rt = { path = "../../../harness/rt/rust" }`})
}

// rustElemLet and rustElemIdx are the load of the elem context: an int is read as `ctx_e[0]`; a String cannot move out of an index (E0508),
// so it is taken out of the array by a pattern, `let [ctx_src] = ctx_e;`, which calls nothing.
func rustElemLet(typ string) string {
	if typ == table.TypeString {
		return "let [" + RustParam + "] = "
	}
	return "let " + RustParam + " = "
}

func rustElemIdx(typ string) string {
	if typ == table.TypeString {
		return ""
	}
	return "[0]"
}

// withoutString drops the explicit string representatives (E, and I) of a fixture that is in na-string.json: a String moved in a loop is
// E0382 there, but the control C has its source outside the loop and compiles, so it stays.
func withoutString(reps map[string]Rep, drop bool) map[string]Rep {
	if !drop {
		return reps
	}
	out := map[string]Rep{}
	for t, r := range reps {
		if t == table.TypeString {
			r.E, r.I = "", ""
			if r.C == "" {
				continue
			}
		}
		out[t] = r
	}
	return out
}

type declType struct{ value, sink string }

// sharedDeclType is the type the shared declarations are filled with: int when the fixture has an int variant (the shared decls are
// the int ones, whatever the row's first control is), else the type of the variants, which must agree.
func sharedDeclType(reps []repVariant) (declType, error) {
	if len(reps) == 0 {
		return declType{}, fmt.Errorf("shared declarations but no variant")
	}
	t := declType{reps[0].val, reps[0].sink}
	for _, rv := range reps {
		if rv.src == table.TypeInt {
			return declType{table.TypeInt, table.TypeInt}, nil
		}
		if rv.val != t.value || rv.sink != t.sink {
			return declType{}, fmt.Errorf("shared declarations: the variants differ in type (%s/%s vs %s/%s)", t.value, t.sink, rv.val, rv.sink)
		}
	}
	return t, nil
}
