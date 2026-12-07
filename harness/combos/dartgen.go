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

// The Dart generator of the combos set (docs/G13-PLAN.md §2): combos/dart/fixtures/<id>/{fixture.dart,main.dart,combo.json}. For every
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
func dartNA(root string) (map[string]string, error) {
	na := map[string]string{}
	data, err := os.ReadFile(filepath.Join(root, "templates", "dart", "combos", "na.json"))
	if os.IsNotExist(err) {
		return na, nil
	} else if err != nil {
		return nil, err
	}
	return na, json.Unmarshal(data, &na)
}

// dartTodo reads templates/dart/combos/todo.json: {"<fixture>": reason}, the fixtures that take-truth cannot take today. They get no
// fixture and no n/a cell, so they are `todo` in the coverage.
func dartTodo(root string) (map[string]string, error) {
	todo := map[string]string{}
	data, err := os.ReadFile(filepath.Join(root, "templates", "dart", "combos", "todo.json"))
	if os.IsNotExist(err) {
		return todo, nil
	} else if err != nil {
		return nil, err
	}
	return todo, json.Unmarshal(data, &todo)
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
	na, err := dartNA(root)
	if err != nil {
		return err
	}
	todo, err := dartTodo(root)
	if err != nil {
		return err
	}
	ctxs := DartContexts(root, na)
	tmpls := map[string]*Template{}
	for _, c := range ctxs {
		if tmpls[c], err = LoadTemplate(root, "dart", c); err != nil {
			return err
		}
	}
	if len(ctxs) == 0 {
		return nil
	}
	reps, err := Read(root, "dart")
	if err != nil {
		return err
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
	out := filepath.Join(root, "combos", "dart", "fixtures")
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
		files, err := dartFixtureFiles(m, reps[id], use, tmpls, driver)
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

// dartFill is the entry's line with the slots filled for an int variant: the source slot is the parameter, the sink slot `sink`, the
// other slots the constant 10*(i+1) of their position (as harness/gen does), {V} the variant's name.
func dartFill(m table.Meaning, l, name, from string) string {
	l = strings.NewReplacer("{TYPE}", "int", "{ZERO}", "0", "{MARK}", "-5").Replace(l)
	for i, s := range m.Slots {
		v := strconv.Itoa(10 * (i + 1))
		if s == from {
			v = dartParam
		} else if s == "SINK" {
			v = "sink"
		}
		l = strings.ReplaceAll(l, "{"+s+"}", v)
	}
	return strings.ReplaceAll(l, "{V}", name)
}

var dartSinkRe = regexp.MustCompile(`\bsink\(`)

type dartPending struct {
	v       dartVariant
	sink    [2]int
	hops    [][2]int
	callees [][2]int
}

func dartFixtureFiles(m table.Meaning, rep Rep, ctxs []string, tmpls map[string]*Template, driver []byte) (map[string][]byte, error) {
	if m.FreshProcess {
		return nil, fmt.Errorf("a fresh_process row is not in the combos set (add its cells to templates/dart/combos/na.json)")
	}
	flows := map[string]table.Flow{}
	for _, f := range m.Flows {
		flows[f.ID] = f
	}
	type repVariant struct{ role, base, from string }
	var reps []repVariant
	for i, id := range []string{rep.E, rep.I, rep.C} {
		switch {
		case id == "":
		case dartRoles[i] == "C":
			reps = append(reps, repVariant{"C", id, m.Control})
		default:
			f, ok := flows[id]
			if !ok || table.FlowType(f) != table.TypeInt || table.SinkType(f) != table.TypeInt {
				return nil, fmt.Errorf("representative %s is not an int flow with an int sink", id)
			}
			reps = append(reps, repVariant{dartRoles[i], id, f.From})
		}
	}
	var lines []string
	emit := func(s string) { lines = append(lines, strings.Split(s, "\n")...) }
	if len(m.Decls) > 0 && !table.PerVariantDecls(m) {
		var ds []string
		for _, l := range m.Decls {
			ds = append(ds, dartFill(m, l, "", ""))
		}
		emit(strings.Join(ds, "\n"))
		emit("")
	}
	ret, async, await := "void", "", ""
	if m.Async {
		ret, async, await = "Future<void>", " async", "await "
	}
	var pend []dartPending
	var names, blocks []string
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
				l = dartFill(m, l, fn, rv.from)
				if dartSinkRe.MatchString(l) {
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
			if Assigns(body, dartParam) {
				return nil, fmt.Errorf("%s: the body assigns to the parameter", fn)
			}
			p, err := tmpls[c].Place(map[string]string{"TYPE": "int", "PARAM": dartParam, "K": rv.role, "FUNC": fn,
				"RET": ret, "ASYNC": async, "AWAIT": await}, body, "")
			if err != nil {
				return nil, err
			}
			start := len(lines)
			if len(m.Decls) > 0 && table.PerVariantDecls(m) {
				var ds []string
				for _, l := range m.Decls {
					ds = append(ds, dartFill(m, l, fn, rv.from))
				}
				emit(strings.Join(ds, "\n"))
				emit("")
			}
			base := len(lines) // the lines of this block start at index base
			lines = append(lines, p.Lines...)
			for len(lines) > 0 && lines[len(lines)-1] == "" {
				lines = lines[:len(lines)-1]
			}
			blocks = append(blocks, strings.Join(lines[start:], "\n"))
			emit("")
			sl := base + p.BodyLine + sinkIdx
			loc := dartSinkRe.FindStringIndex(lines[sl])
			pv := dartPending{v: dartVariant{Func: fn, Base: rv.base, Ctx: c}, sink: [2]int{sl + 1, loc[0] + 1}}
			for _, h := range p.Hops {
				pv.v.Hops = append(pv.v.Hops, dartHop{Edge: h.Name})
				pv.hops = append(pv.hops, [2]int{base + h.Line, h.Col})
				if h.Callee == "" {
					pv.callees = append(pv.callees, [2]int{})
					continue
				}
				d, ok := p.CalleeAt[h.Callee]
				if !ok {
					return nil, fmt.Errorf("%s: hop %s names the undefined callee %q", c, h.Name, h.Callee)
				}
				pv.v.Hops[len(pv.v.Hops)-1].Callee = d.Callee
				pv.callees = append(pv.callees, [2]int{base + d.Line, d.Col})
			}
			pend = append(pend, pv)
			names = append(names, fn)
		}
	}
	head := "import 'package:rivus_bench_rt/rt.dart';\n\nvoid fixture() {\n  @@PROBE fixture|fixture@@\n  t(1);\n}\n\n" + gen.FlowMarker + "\n\n"
	skip := strings.Count(head, "\n")
	site := func(p [2]int) string { return "fixture.dart:" + strconv.Itoa(skip+p[0]) + ":" + strconv.Itoa(p[1]) }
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
	for i, b := range blocks {
		for _, p := range gen.CheckDart([]byte(b)) {
			problems = append(problems, names[i]+": "+p)
		}
		if d, _, _ := gen.CountDart([]byte(b)); d > gen.MaxDVariant {
			problems = append(problems, fmt.Sprintf("%s: %d d() sites (limit %d per variant)", names[i], d, gen.MaxDVariant))
		}
	}
	probed, perrs := gen.FillProbes([]byte(full))
	problems = append(append(problems, perrs...), gen.Wrapped(probed)...)
	if len(problems) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	rec, err := json.MarshalIndent(map[string]any{"variants": variants}, "", " ")
	if err != nil {
		return nil, err
	}
	return map[string][]byte{"fixture.dart": probed, "main.dart": driver, "combo.json": append(rec, '\n')}, nil
}
