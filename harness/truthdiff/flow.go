package truthdiff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"strings"
)

// flowVerdictFields are the verdict fields of every kind of flow rows (the flow rows, and those of the axes, combos and lists).
var flowVerdictFields = []string{"flow", "implicit", "type", "sink_type"}

func init() {
	Register(Kind{
		Name:           "flow",
		Read:           readFlow,
		PositionFields: []string{"source", "sink"},
		VerdictFields:  flowVerdictFields,
	})
}

// decodeLines reads a JSON Lines file with numbers kept as json.Number.
func decodeLines(data []byte) ([]map[string]any, error) {
	var out []map[string]any
	for i, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(line))
		dec.UseNumber()
		m := map[string]any{}
		if err := dec.Decode(&m); err != nil {
			return nil, fmt.Errorf("line %d: %v", i+1, err)
		}
		out = append(out, m)
	}
	return out, nil
}

// readFlow reads truth/<lang>/<fixture>.flow.jsonl; the key is (lang, fixture, id).
func readFlow(t Tree) ([]Row, error) { return readFlowAt(t, "flow", "truth/", 3, "") }

// readFlowAt reads <prefix><lang>/[truth/]<fixture>.flow.jsonl: depth is the number of path parts.
// A dir ("ret", "xmod") is part of the key; the path must have "return" (or "xmod") as its third part then.
func readFlowAt(t Tree, kind, prefix string, depth int, dir string) ([]Row, error) {
	files, err := t.Files(prefix)
	if err != nil {
		return nil, err
	}
	var rows []Row
	seen := map[string]bool{}
	for _, f := range files {
		parts := strings.Split(f.Path, "/")
		if len(parts) != depth || !strings.HasSuffix(parts[depth-1], ".flow.jsonl") {
			continue
		}
		if !pathWanted(parts, dir) {
			continue
		}
		lang := parts[1]
		recs, err := decodeLines(f.Data)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", f.Path, err)
		}
		for _, m := range recs {
			fixture, _ := m["fixture"].(string)
			id, _ := m["id"].(string)
			if id == "" {
				return nil, fmt.Errorf("%s: flow row without id", f.Path)
			}
			if fixture == "" {
				fixture = strings.TrimSuffix(path.Base(f.Path), ".flow.jsonl")
			}
			key := lang + "/" + fixture + "/" + id
			if dir != "" {
				key = lang + "/" + dir + "/" + fixture + "/" + id
			}
			if seen[key] {
				return nil, fmt.Errorf("%s: duplicate flow key %s", f.Path, key)
			}
			seen[key] = true
			// An absent type is int (docs/SPEC.md §5): a format change, not a row change.
			if _, ok := m["type"]; !ok {
				m["type"] = "int"
			}
			delete(m, "fixture")
			delete(m, "id")
			ctx, _ := m["ctx"].(string)
			if kind != "flow" {
				delete(m, "combo") // derived from lang, fixture and ctx: it is in the key
				splitHops(m)
			}
			rows = append(rows, Row{Kind: kind, Lang: lang, Fixture: fixture, Key: key, Fields: m, Ctx: ctx})
		}
	}
	return rows, nil
}

// pathWanted tells whether a file of the path parts is read by a reader of dir. The readers of no dir
// (dir == "") read nothing under <prefix><lang>/return/ or xmod/; the readers of "ret" (or "xmod") read only
// <prefix><lang>/return/truth/ (xmod/truth/) files, so a stray file elsewhere under those trees is not truth.
func pathWanted(parts []string, dir string) bool {
	if parts[0] == "programs" || parts[0] == "stdlib" || parts[0] == "axes" || parts[0] == "codegen" || parts[0] == "library" { // <tree>/<lang>/truth/<file>, <tree> being programs, stdlib, axes, codegen or library
		return len(parts) == 4 && parts[2] == "truth"
	}
	sub := ""
	if len(parts) > 2 {
		sub = map[string]string{"return": "ret", "xmod": "xmod", "async": "async", "dyn": "dyn", "nest": "nest", "try": "try"}[parts[2]] // the trees under combos/<lang>/: their dir
	}
	if dir == "" {
		return sub == ""
	}
	return sub == dir && len(parts) > 3 && parts[3] == "truth"
}
