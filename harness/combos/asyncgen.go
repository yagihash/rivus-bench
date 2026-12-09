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

// asyncDartDir is the Dart async set: combos/dart/async/fixtures, in the argument direction, or with ret in the return one.
func asyncDartDir(root string, ret bool) (dartDir, error) {
	d, err := argDartDir(root)
	if err != nil {
		return d, err
	}
	ctxs := AsyncContexts("dart")
	na := map[string]string{}
	for k, v := range d.na {
		if id, ok := strings.CutSuffix(k, "@pkg"); ok {
			for _, c := range ctxs {
				na[id+"@"+c] = v
			}
		}
	}
	for _, f := range []string{"na", "todo"} { // an n/a or todo cell has no fixture; the coverage tells the two apart
		cells, err := readReasons(root, "dart", "async/"+f)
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
		if na[c] == "" && (!ret || fileExists(AsyncTemplatePath(root, "dart", c, true))) {
			use = append(use, c)
		}
	}
	d.ctxs, d.na, d.out, d.imports, d.onceLoop = use, na, filepath.Join("combos", "dart", "async", "fixtures"), "import 'dart:async';\n", true
	d.load = func(root, lang, ctx string) (*Template, error) { return LoadAsyncTemplate(root, lang, ctx, ret) }
	d.hopOrder = map[string][]string{"listen": {"stream-add", "stream-event", "arg-param"}} // the value is added, then delivered; the listener is written first in the text
	if ret {
		d.intOnly, d.rewrite, d.callerSink, d.suffix = true, true, true, asyncRetSuffix
		d.hopOrder = map[string][]string{"await": {"arg-param", "return-result"}, "then": {"then-callback", "return-result"},
			"listen": {"arg-param", "return-result", "stream-add", "stream-event"}, "awaitfor": {"stream-add", "stream-event"}}
	}
	return d, nil
}

// asyncGoDir is the Go async set (the argument direction): combos/go/async/fixtures, one package like a base fixture. A fixture whose
// `pkg` cell is n/a has no fixture here either; the cells of templates/go/combos/async/na.json and todo.json are skipped.
func asyncGoDir(root string) (goDir, error) {
	d := argDir(root, "go")
	cells := map[string]string{}
	for _, f := range []string{"na", "todo"} {
		m, err := readReasons(root, "go", "async/"+f)
		if err != nil {
			return d, err
		}
		for k, v := range m {
			if !strings.HasSuffix(k, ":ret") { // the return direction is not generated yet
				cells[k] = v
			}
		}
	}
	var use []string
	for _, c := range AsyncContexts("go") {
		if cells[c] == "" && fileExists(AsyncTemplatePath(root, "go", c, false)) {
			use = append(use, c)
		}
	}
	d.ctxs, d.cells, d.out, d.set = use, cells, filepath.Join("combos", "go", "async"), "go/async/fixtures"
	d.load = func(root, lang, ctx string) (*Template, error) { return LoadAsyncTemplate(root, lang, ctx, false) }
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
	return d, nil
}

// GenerateAsync is gen-combos -dir async: it writes combos/<lang>/async/fixtures from templates/<lang>/combos/async (both directions;
// Dart, and Go's argument direction).
func GenerateAsync(root, lang string) error {
	if lang == "go" {
		d, err := asyncGoDir(root)
		if err != nil {
			return err
		}
		return generateGoFixtures(root, "go", d)
	}
	if lang != "dart" {
		return fmt.Errorf("gen-combos -dir async: no generator for %s yet", lang)
	}
	for _, ret := range []bool{false, true} {
		d, err := asyncDartDir(root, ret)
		if err != nil {
			return err
		}
		if err := generateDartFixtures(root, d); err != nil {
			return err
		}
	}
	return nil
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
