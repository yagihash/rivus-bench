package combos

import (
	"fmt"
	"path/filepath"
	"strings"
)

// G18: the async contexts (combos/<lang>/async). The Dart generator is the one of the argument direction with the templates of
// templates/dart/combos/async (<ctx>.tmpl) and the cells of templates/dart/combos/async/na.json and todo.json (`<fixture>@<ctx>` or
// `<ctx>`; the `:ret` cells of the return direction are not read here). A fixture whose `pkg` cell is n/a (or todo, so it has no fixture)
// has the same state in every async context, and no async fixture: the async contexts do not widen the representatives.

// asyncDartDir is the Dart async set: combos/dart/async/fixtures.
func asyncDartDir(root string) (dartDir, error) {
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
			if strings.Contains(k, ":") { // the return direction
				continue
			}
			na[k] = v
		}
	}
	var use []string
	for _, c := range ctxs {
		if na[c] == "" {
			use = append(use, c)
		}
	}
	return dartDir{ctxs: use, na: na, todo: d.todo, out: filepath.Join("combos", "dart", "async", "fixtures"), imports: "import 'dart:async';\n", onceLoop: true,
		hopOrder: map[string][]string{"listen": {"stream-add", "stream-event", "arg-param"}}, // the value is added, then delivered; the listener is written first in the text
		load:     func(root, lang, ctx string) (*Template, error) { return LoadAsyncTemplate(root, lang, ctx, false) }}, nil
}

// GenerateAsync is gen-combos -dir async: it writes combos/<lang>/async/fixtures from templates/<lang>/combos/async (the argument
// direction; Dart so far).
func GenerateAsync(root, lang string) error {
	if lang != "dart" {
		return fmt.Errorf("gen-combos -dir async: no generator for %s yet", lang)
	}
	d, err := asyncDartDir(root)
	if err != nil {
		return err
	}
	return generateDartFixtures(root, d)
}
