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

// GenerateAsync is gen-combos -dir async: it writes combos/<lang>/async/fixtures from templates/<lang>/combos/async (both directions;
// Dart so far).
func GenerateAsync(root, lang string) error {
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
