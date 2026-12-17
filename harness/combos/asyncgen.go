package combos

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// G18: the async contexts (combos/<lang>/async). The Dart generator is the one of the argument direction with the templates of
// templates/dart/combos/async (<ctx>.tmpl) and the cells of templates/dart/combos/async/na.json and todo.json (`<fixture>@<ctx>` or
// `<ctx>`; the return direction has `:ret` after the context). The return direction (<ctx>.ret.tmpl) is generated into the same tree,
// in the directory <fixture>--ret next to <fixture>, and taken with it. A fixture whose `pkg` cell is n/a (or todo, so it has no
// fixture) has the same state in every async context, and no async fixture: the async contexts do not widen the representatives.

// asyncRetSuffix is the suffix of the directory of a fixture's return direction in the async tree.
const asyncRetSuffix = "--ret"

// treeDartDir is the Dart set of a tree: combos/dart/<tree>/fixtures (the async set, the dyn set of G22, ...), in the argument direction, or with ret in the return one.
func treeDartDir(root, tree string, ret bool) (dartDir, error) {
	d, err := argDartDir(root)
	if err != nil {
		return d, err
	}
	ctxs := TreeContexts(tree, "dart")
	na := map[string]string{}
	for k, v := range d.na {
		if id, ok := strings.CutSuffix(k, "@pkg"); ok {
			for _, c := range ctxs {
				na[id+"@"+c] = v
			}
		}
	}
	for _, f := range []string{"na", "todo"} { // an n/a or todo cell has no fixture; the coverage tells the two apart
		cells, err := readReasons(root, "dart", tree+"/"+f)
		if err != nil {
			return d, err
		}
		for k, v := range cells {
			if base, isRet := strings.CutSuffix(k, ":ret"); isRet == ret {
				na[base] = v
			}
		}
	}
	var use []string
	for _, c := range ctxs {
		if na[c] == "" && fileExists(TreeTemplatePath(root, "dart", tree, c, ret)) {
			use = append(use, c)
		}
	}
	d.ctxs, d.na, d.out, d.imports, d.onceLoop = use, na, filepath.Join("combos", "dart", tree, "fixtures"), "import 'dart:async';\n", true
	d.load = func(root, lang, ctx string) (*Template, error) { return LoadTreeTemplate(root, lang, tree, ctx, ret) }
	d.hopOrder = map[string][]string{"listen": {"stream-add", "stream-event", "arg-param"}, "listen-async": {"stream-add", "stream-event", "arg-param"}} // the value is added, then delivered; the listener is written first in the text
	if ret {
		d.intOnly, d.rewrite, d.callerSink, d.suffix = true, true, true, asyncRetSuffix
		d.hopOrder = map[string][]string{"await": {"arg-param", "return-result"}, "then": {"then-callback", "return-result"},
			"listen": {"arg-param", "return-result", "stream-add", "stream-event"}, "listen-async": {"arg-param", "return-result", "stream-add", "stream-event"}, "awaitfor": {"stream-add", "stream-event"}}
	}
	return d, nil
}

// treeGoDir is the Go set of a tree: combos/go/<tree>/fixtures (the async set, the dyn set of G22, ...), one package like a base fixture, in the
// argument direction or (ret) the return one, whose fixtures are <fixture>--ret. A fixture whose `pkg` cell is n/a has no fixture here
// either; the cells of templates/go/combos/<tree>/na.json and todo.json (`<fixture>@<ctx>` or `<ctx>`, with `:ret` for the return direction) are skipped.
func treeGoDir(root, tree string, ret bool) (goDir, error) {
	d := argDir(root, "go")
	cells := map[string]string{}
	for _, f := range []string{"na", "todo"} {
		m, err := readReasons(root, "go", tree+"/"+f)
		if err != nil {
			return d, err
		}
		for k, v := range m {
			if base, isRet := strings.CutSuffix(k, ":ret"); isRet == ret {
				cells[base] = v
			}
		}
	}
	var use []string
	for _, c := range TreeContexts(tree, "go") {
		if cells[c] == "" && fileExists(TreeTemplatePath(root, "go", tree, c, ret)) {
			use = append(use, c)
		}
	}
	d.ctxs, d.cells, d.out, d.set = use, cells, filepath.Join("combos", "go", tree), "go/"+tree+"/fixtures"
	d.load = func(root, lang, ctx string) (*Template, error) { return LoadTreeTemplate(root, lang, tree, ctx, ret) }
	d.na = func(root, lang string) (map[string]string, error) {
		base, err := readReasons(root, lang, "na")
		out := map[string]string{}
		for k, v := range base {
			if id, ok := strings.CutSuffix(k, "@pkg"); ok {
				out[id] = v
			}
		}
		return out, err
	}
	d.hopOrder = map[string][]string{"chan": {"chan-send", "chan-recv"}} // the value is sent, then received; the receiver is written first in the text
	if ret {
		d.intOnly, d.rewrite, d.callerSink, d.suffix = true, true, true, asyncRetSuffix
		d.hopOrder = map[string][]string{"go": {"arg-param", "return-result"}, "wg": {"arg-param", "return-result"},
			"chan": {"arg-param", "chan-send", "chan-recv"}} // the goroutine's function is written first, its send before the caller's receive
	}
	return d, nil
}

// treeRustDir is the Rust async (G18) or dyn (G22) set (tree): combos/rust/<tree>/fixtures, one crate like a base fixture, in the argument direction or (ret) the
// return one, whose crates are <fixture>--ret. The cells that are n/a or todo for `pkg` are the same for every async context (the
// contexts do not widen the representatives), and the fixtures of ret/na.json (form X) have no return crate; the cells of
// templates/rust/combos/async/na.json and todo.json (`<fixture>@<ctx>`, or `<ctx>` for the whole context, with `:ret` for the return
// direction) have no variant.
func treeRustDir(root, tree string, ret bool) (rustDir, error) {
	d, err := argRustDir(root)
	if err != nil {
		return d, err
	}
	ctxs := TreeContexts(tree, "rust")
	for _, m := range []map[string]string{d.na, d.todo} {
		for k, v := range m {
			if id, ok := strings.CutSuffix(k, "@pkg"); ok {
				for _, c := range ctxs {
					m[id+"@"+c] = v
				}
			}
		}
	}
	for f, m := range map[string]map[string]string{"na": d.na, "todo": d.todo} {
		cells, err := readReasons(root, "rust", tree+"/"+f)
		if err != nil {
			return d, err
		}
		for k, v := range cells {
			if base, isRet := strings.CutSuffix(k, ":ret"); isRet == ret {
				m[base] = v
			}
		}
	}
	var use []string
	for _, c := range ctxs {
		if d.na[c] == "" && d.todo[c] == "" && fileExists(TreeTemplatePath(root, "rust", tree, c, ret)) {
			use = append(use, c)
		}
	}
	d.ctxs, d.out = use, filepath.Join("combos", "rust", tree, "fixtures")
	d.load = func(root, lang, ctx string) (*Template, error) { return LoadTreeTemplate(root, lang, tree, ctx, ret) }
	if ret {
		d.ret, d.suffix = true, asyncRetSuffix
		if d.retNA, err = readReasons(root, "rust", filepath.Join("ret", "na")); err != nil {
			return d, err
		}
	}
	return d, nil
}

// GenerateAsync is gen-combos -dir async: it writes combos/<lang>/async/fixtures from templates/<lang>/combos/async (both directions
// for the three languages).
func GenerateAsync(root, lang string) error { return GenerateTree(root, lang, TreeAsync) }

// GenerateTree is gen-combos -dir async or dyn (both directions, for the three languages).
func GenerateTree(root, lang, tree string) error {
	if lang == "rust" {
		for _, ret := range treeDirs(tree) {
			d, err := treeRustDir(root, tree, ret)
			if tree == TreeNest { // G23: its templates are the base ones, composed
				d, err = nestRustDir(root, ret)
			}
			if tree == TreeTry { // TRY-a: the argument direction, a pick of fixtures
				d, err = tryRustDir(root)
			}
			if err != nil {
				return err
			}
			if err := generateRustFixtures(root, d); err != nil {
				return err
			}
		}
		return nil
	}
	if lang == "go" {
		for _, ret := range treeDirs(tree) {
			d, err := treeGoDir(root, tree, ret)
			if tree == TreeNest { // G23: its templates are the base ones, composed
				d, err = nestGoDir(root, ret)
			}
			if tree == TreeTry { // TRY-a: the argument direction, a pick of fixtures
				d, err = tryGoDir(root)
			}
			if err != nil {
				return err
			}
			if err := generateGoFixtures(root, "go", d); err != nil {
				return err
			}
		}
		return nil
	}
	if lang != "dart" {
		return fmt.Errorf("gen-combos -dir async: no generator for %s", lang)
	}
	for _, ret := range treeDirs(tree) {
		d, err := treeDartDir(root, tree, ret)
		if tree == TreeNest { // G23: its templates are the base ones, composed
			d, err = nestDartDir(root, ret)
		}
		if tree == TreeTry { // TRY-a: the argument direction, a pick of fixtures
			d, err = tryDartDir(root)
		}
		if err != nil {
			return err
		}
		if err := generateDartFixtures(root, d); err != nil {
			return err
		}
	}
	return nil
}

// treeDirs are the directions of a tree: the argument one, and the return one except in the try tree (TRY-a), which has no return direction.
func treeDirs(tree string) []bool {
	if tree == TreeTry {
		return []bool{false}
	}
	return []bool{false, true}
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
