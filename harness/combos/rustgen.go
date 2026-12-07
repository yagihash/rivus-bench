package combos

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// The Rust generator of the combos set (docs/G13-PLAN.md §2): combos/rust/fixtures/<id>/{fixture.rs,main.rs,Cargo.toml,combo.json}. A
// fixture has, for every representative (E, I, C of reps.json) and every context that has a template, one variant function: the row's
// body, with the slot of the source replaced by the context's parameter, inside the context's shape. combo.json records the variants and
// the position of every marker; take-truth reads it (harness/truth.ComboVariant), no position is typed.

// RustParam is the name the body reads in place of the slot that held source().
const RustParam = "ctx_src"

var rustRoles = []struct{ role, k string }{{"E", "e"}, {"I", "i"}, {"C", "c"}}

// GenerateRustFixtures writes combos/rust/fixtures from the representatives of reps.json and the context templates. The cells of
// templates/rust/combos/na.json (`<fixture>@<ctx>`: the reason) are skipped.
func GenerateRustFixtures(root string) error {
	const lang = "rust"
	ctxs := TemplateContexts(root, lang)
	if len(ctxs) == 0 {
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
	// templates/rust/combos/todo.json: {"<fixture>": reason}, the fixtures the generator cannot build today. They get no fixture and no
	// n/a cell, so they are `todo` in the coverage.
	todo := map[string]string{}
	if data, err := os.ReadFile(filepath.Join(root, "templates", lang, "combos", "todo.json")); err == nil {
		if err := json.Unmarshal(data, &todo); err != nil {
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
	driver, err := os.ReadFile(filepath.Join(root, "harness", "gen", "driver_rust.tmpl"))
	if err != nil {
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
		if todo[id] != "" {
			continue
		}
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
		files, err := rustFixtureFiles(id, m, reps[id], use, tmpls, driver)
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

// rustFill is the entry's line with the slots filled for an int variant (as harness/gen does): the source slot is the parameter, the sink
// slot `sink`, the other slots the constant 10*(i+1) of their position, {V} the variant's name.
func rustFill(m table.Meaning, l, name, from, param string) string {
	l = strings.NewReplacer("{TYPE}", "i64", "{ZERO}", "0", "{MARK}", "-5").Replace(l)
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

var rustUseRe = map[string]*regexp.Regexp{"d": regexp.MustCompile(`\bd\(\)`), "sink": regexp.MustCompile(`\bsink\(`), "source": regexp.MustCompile(`\bsource\(`)}

func rustFixtureFiles(id string, m table.Meaning, rep Rep, ctxs []string, tmpls map[string]*Template, driver []byte) (map[string][]byte, error) {
	if m.FreshProcess {
		return nil, fmt.Errorf("a fresh_process row is not in the combos set")
	}
	flows := map[string]table.Flow{}
	for _, f := range m.Flows {
		flows[f.ID] = f
	}
	type repVariant struct{ role, k, base, from string }
	var reps []repVariant
	for i, r := range []string{rep.E, rep.I, rep.C} {
		role, k := rustRoles[i].role, rustRoles[i].k
		switch f, ok := flows[r]; {
		case r == "":
		case role == "C":
			reps = append(reps, repVariant{role, k, r, m.Control})
		case ok && table.FlowType(f) == table.TypeInt && table.SinkType(f) == table.TypeInt:
			reps = append(reps, repVariant{role, k, r, f.From})
		default:
			return nil, fmt.Errorf("representative %s is not an int flow with an int sink", r)
		}
	}
	var lines []string
	emit := func(s string) { lines = append(lines, strings.Split(s, "\n")...) }
	// The shared declarations go inside the function of each variant (items of a function body), not once at the top: a call in a shared
	// helper would otherwise be seen from every context, and a call has one context (take-truth checks it).
	var shared []string
	if len(m.Decls) > 0 && !table.PerVariantDecls(m) {
		for _, l := range m.Decls {
			shared = append(shared, strings.Split(rustFill(m, l, "", "", RustParam), "\n")...)
		}
	}
	type pos struct{ line, col int }
	type pending struct {
		v       comboVariant
		sink    pos
		hops    []pos
		callees []string
		calleeP []pos
	}
	var pend []pending
	for _, rv := range reps {
		for _, c := range ctxs {
			fn := table.FuncName(rv.base)
			if rv.role == "C" {
				fn = table.CtrlName
			}
			fn += "_" + c
			var body []string
			sinkIdx := -1
			for _, l := range m.Body {
				l = rustFill(m, l, fn, rv.from, RustParam)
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
			if Assigns(body, RustParam) {
				return nil, fmt.Errorf("%s: the body assigns to the parameter", fn)
			}
			body = append(append([]string{}, shared...), body...)
			sinkIdx += len(shared)
			p, err := tmpls[c].Place(map[string]string{"TYPE": "i64", "PARAM": RustParam, "K": rv.role, "k": rv.k, "FUNC": fn}, body, "")
			if err != nil {
				return nil, err
			}
			block := strings.Join(p.Lines, "\n")
			if len(m.Decls) > 0 && table.PerVariantDecls(m) {
				var ds []string
				for _, l := range m.Decls {
					ds = append(ds, rustFill(m, l, fn, rv.from, RustParam))
				}
				emit(strings.Join(ds, "\n"))
				emit("")
			}
			for _, pr := range gen.CheckRust([]byte(block)) {
				return nil, fmt.Errorf("%s: %s", fn, pr)
			}
			if d, _, _ := gen.CountRust([]byte(block)); d > gen.MaxDVariant {
				return nil, fmt.Errorf("%s: %d d() sites (limit %d per variant)", fn, d, gen.MaxDVariant)
			}
			base := len(lines)
			lines = append(lines, p.Lines...)
			for len(lines) > 0 && lines[len(lines)-1] == "" {
				lines = lines[:len(lines)-1]
			}
			emit("")
			sl := p.BodyLine + sinkIdx
			pv := pending{v: comboVariant{Func: fn, Base: rv.base, Ctx: c}, sink: pos{base + sl + 1, strings.Index(lines[base+sl], "sink(") + 1}}
			for _, h := range p.Hops {
				pv.v.Hops = append(pv.v.Hops, comboHop{Edge: h.Name})
				pv.hops = append(pv.hops, pos{base + h.Line, h.Col})
				callee, cp := "", pos{}
				if h.Callee != "" {
					d, ok := p.CalleeAt[h.Callee]
					if !ok {
						return nil, fmt.Errorf("%s: hop %s names the undefined callee %q", c, h.Name, h.Callee)
					}
					callee, cp = d.Callee, pos{base + d.Line, d.Col}
				}
				pv.callees = append(pv.callees, callee)
				pv.calleeP = append(pv.calleeP, cp)
			}
			pend = append(pend, pv)
		}
	}
	text := strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
	names := []string{}
	for _, n := range []string{"d", "sink", "source"} {
		if rustUseRe[n].MatchString(text) {
			names = append(names, n)
		}
	}
	asm := ""
	if strings.Contains(text, "asm!(") { // as the template part of the base row: the macro is for x86_64 only
		asm = "#[cfg(target_arch = \"x86_64\")]\nuse std::arch::asm;\n"
	}
	head := "use crate::rt::{p, t};\n" + asm + "\npub fn fixture() {\n    @@PROBE fixture|fixture@@\n    t(1);\n}\n\n" + gen.FlowMarker + "\n\nuse crate::rt::{" + strings.Join(names, ", ") + "};\n\n"
	n := strings.Count(head, "\n")
	site := func(p pos) string { return "fixture.rs:" + strconv.Itoa(n+p.line) + ":" + strconv.Itoa(p.col) }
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
	return map[string][]byte{"fixture.rs": probed, "main.rs": driver, "Cargo.toml": rustCargoToml(id), "combo.json": append(rec, '\n')}, nil
}

// rustCargoToml is the Cargo.toml of a fixture of fixtures/rust with no crate of its own (harness/gen cargoToml, which is not exported).
func rustCargoToml(id string) []byte {
	return []byte(`# Code generated by harness generate; DO NOT EDIT.
[package]
name = "` + id + `"
version = "0.0.0"
edition = "` + gen.RustEdition + `"
publish = false

[[bin]]
name = "` + id + `"
path = "main.rs"

[profile.dev]
opt-level = 0
debug = 1
incremental = false
panic = "unwind"
`)
}
