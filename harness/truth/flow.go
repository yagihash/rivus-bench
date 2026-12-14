package truth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/table"
)

// variantSpan returns the line index of the declaration of the variant function name and of
// the line that closes it (a lone "}" at the start of the line). With decls, the span starts at the variant's own declarations, the
// block of lines above the function that mention its name (an entry with fresh_process sets its source in an initializer there, §4.3).
func variantSpan(lines []string, name string, decls bool) (from, to int, err error) {
	name = regexp.QuoteMeta(name)
	word := regexp.MustCompile(name + `\b`) // the name ends a word, a declaration may prefix it (`pkg_` + name): `ctrl_1` is not in `ctrl_10`
	decl := regexp.MustCompile(`\b` + name + `\(\) (?:async )?\{(?:rt\.P\("[^"]*"\))?$`)
	for i, l := range lines {
		if decl.MatchString(l) {
			for j := i + 1; j < len(lines); j++ {
				if lines[j] == "}" {
					if decls {
						k := i
						for k > 0 && lines[k-1] == "" {
							k--
						}
						start := k
						for start > 0 && lines[start-1] != "" {
							start--
						}
						if k < i && word.MatchString(strings.Join(lines[start:k], "\n")) {
							return start, j, nil
						}
					}
					return i, j, nil
				}
			}
		}
	}
	return 0, 0, fmt.Errorf("variant function %s not found in the fixture", name)
}

// at returns the position file:line:col of the one call of fn (source or sink) in lines[from:to].
func at(file string, lines []string, from, to int, fn string) (string, error) {
	re := regexp.MustCompile(`\b` + fn + `\(`)
	pos := ""
	for i := from; i < to; i++ {
		for _, m := range re.FindAllStringIndex(lines[i], -1) {
			if pos != "" {
				return "", fmt.Errorf("more than one %s() in one variant", fn)
			}
			pos = fmt.Sprintf("%s:%d:%d", file, i+1, m[0]+1)
		}
	}
	if pos == "" {
		return "", fmt.Errorf("no %s() in the variant", fn)
	}
	return pos, nil
}

// flowRow is the flow row of the variant function fn: the positions of its source() and sink() found in the variant's span of the
// source lines. fresh is the row's fresh_process (the span then includes the variant's own declarations). sinkAt, if not empty, is
// the position of the sink that the generator recorded, for a sink outside the variant (the combos set); it must be a call of the sink,
// in file or in one of others (the lines of the other files of the fixture, by path).
func flowRow(id, file string, lines []string, others map[string][]string, fresh bool, fn, fid, typ, sinkTyp, sinkAt string, flow, implicit bool) (map[string]any, error) {
	srcFn, sinkFn := "source", "sink"
	str := func(f string) string { // the string form of the runtime function: Go and Dart sinkString, Rust sink_string
		if strings.HasSuffix(file, ".rs") {
			return f + "_string"
		}
		return f + "String"
	}
	if typ == table.TypeString {
		srcFn = str("source")
	}
	if sinkTyp == table.TypeString {
		sinkFn = str("sink")
	}
	from, to, err := variantSpan(lines, fn, fresh)
	if err != nil {
		return nil, err
	}
	so, err := at(file, lines, from, to, srcFn)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	si := sinkAt
	if sinkAt == "" {
		if si, err = at(file, lines, from, to, sinkFn); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
	} else {
		var l, c int
		in, sl := file, lines
		for f, ls := range others {
			if strings.HasPrefix(sinkAt, f+":") {
				in, sl = f, ls
			}
		}
		if _, err := fmt.Sscanf(strings.TrimPrefix(sinkAt, in+":"), "%d:%d", &l, &c); err != nil || !strings.HasPrefix(sinkAt, in+":") || l < 1 || l > len(sl) || c < 1 || c > len(sl[l-1]) || !strings.HasPrefix(sl[l-1][c-1:], sinkFn+"(") {
			return nil, fmt.Errorf("%s: the recorded sink %s is not a call of %s", fn, sinkAt, sinkFn)
		}
	}
	row := map[string]any{"fixture": id, "flow": flow, "func": fn, "id": fid, "implicit": implicit, "sink": si, "source": so, "type": typ}
	if sinkTyp != typ {
		row["sink_type"] = sinkTyp // only where the sink's type differs (§3)
	}
	return row, nil
}

// FlowLines renders truth/<lang>/<id>.flow.jsonl (§3): from the table's flows, and the
// positions of source() and sink() found in the fixture's variant functions. Nothing else
// comes from the fixture or the table.
func FlowLines(id, file, src string, m table.Meaning) ([]byte, error) {
	lines := strings.Split(src, "\n")
	var out []string
	add := func(fn, fid, typ, sinkTyp string, flow, implicit bool) error {
		row, err := flowRow(id, file, lines, nil, m.FreshProcess, fn, fid, typ, sinkTyp, "", flow, implicit)
		if err != nil {
			return err
		}
		b, err := Canon(row)
		out = append(out, string(b))
		return err
	}
	for _, f := range m.Flows {
		if err := add(table.FuncName(f.ID), f.ID, table.FlowType(f), table.SinkType(f), true, f.Implicit); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
	}
	for _, c := range table.Controls(m) {
		if err := add(c.Name, c.ID, table.ControlSource(m, c), c.Sink, false, false); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
	}
	sort.Strings(out)
	return []byte(strings.Join(out, "")), nil
}

// CheckFlowRows checks the flow rows of one truth file (§3): every line is a JSON object with
// a `type` that is "int" or "string". name is used in the messages.
func CheckFlowRows(name string, data []byte) error {
	var errs []string
	for i, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if l == "" {
			continue
		}
		var row map[string]any
		if err := json.Unmarshal([]byte(l), &row); err != nil {
			errs = append(errs, fmt.Sprintf("%s:%d: not a JSON object: %v", name, i+1, err))
			continue
		}
		if st, ok := row["sink_type"]; ok && (st != table.TypeInt && st != table.TypeString || st == row["type"]) {
			errs = append(errs, fmt.Sprintf("%s:%d: flow row `sink_type` is %v, want \"int\" or \"string\" and different from `type`", name, i+1, st))
		}
		for _, k := range []string{"fixture", "flow", "func", "id", "implicit", "sink", "source"} {
			if _, ok := row[k]; !ok {
				errs = append(errs, fmt.Sprintf("%s:%d: flow row without `%s`", name, i+1, k))
			}
		}
		switch t, ok := row["type"]; {
		case !ok:
			errs = append(errs, fmt.Sprintf("%s:%d: flow row without `type`", name, i+1))
		case t != table.TypeInt && t != table.TypeString:
			errs = append(errs, fmt.Sprintf("%s:%d: flow row `type` is %v, want \"int\" or \"string\"", name, i+1, t))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return nil
}

// CheckFlowFiles runs CheckFlowRows on every truth/<lang>/*.flow.jsonl under root.
func CheckFlowFiles(root, lang string) []string {
	return CheckFlowDir(root, filepath.Join("truth", lang))
}

// CheckFlowDir is CheckFlowFiles for the *.flow.jsonl files of the directory dir (relative to root).
func CheckFlowDir(root, dir string) []string {
	files, gerr := filepath.Glob(filepath.Join(root, dir, "*.flow.jsonl"))
	var errs []string
	if gerr != nil {
		errs = append(errs, gerr.Error())
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err == nil {
			err = CheckFlowRows(filepath.Join(dir, filepath.Base(f)), data)
		}
		if err != nil {
			errs = append(errs, err.Error())
		}
	}
	return errs
}
