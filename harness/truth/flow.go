package truth

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// variantSpan returns the line index of the declaration of the variant function name and of
// the line that closes it (a lone "}" at the start of the line).
func variantSpan(lines []string, name string) (from, to int, err error) {
	decl := regexp.MustCompile(`\b` + name + `\(\) (?:async )?\{$`)
	for i, l := range lines {
		if decl.MatchString(l) {
			for j := i + 1; j < len(lines); j++ {
				// the Dart generator puts the end hook of the body on the closing line (gen.FillProbes)
				if lines[j] == "}" || strings.HasPrefix(lines[j], gen.ProbeTail) {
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

// FlowLines renders truth/<lang>/<id>.flow.jsonl (§3): from the table's flows, and the
// positions of source() and sink() found in the fixture's variant functions. Nothing else
// comes from the fixture or the table.
func FlowLines(id, file, src string, m table.Meaning) ([]byte, error) {
	lines := strings.Split(src, "\n")
	var out []string
	add := func(fn, fid string, flow, implicit bool) error {
		from, to, err := variantSpan(lines, fn)
		if err != nil {
			return err
		}
		so, err := at(file, lines, from, to, "source")
		if err != nil {
			return fmt.Errorf("%s: %w", fn, err)
		}
		si, err := at(file, lines, from, to, "sink")
		if err != nil {
			return fmt.Errorf("%s: %w", fn, err)
		}
		b, err := Canon(map[string]any{"fixture": id, "flow": flow, "func": fn, "id": fid, "implicit": implicit, "sink": si, "source": so})
		out = append(out, string(b))
		return err
	}
	for _, f := range m.Flows {
		if err := add(table.FuncName(f.ID), f.ID, true, f.Implicit); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
	}
	if err := add(table.CtrlName, table.CtrlID, false, false); err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}
	sort.Strings(out)
	return []byte(strings.Join(out, "")), nil
}
