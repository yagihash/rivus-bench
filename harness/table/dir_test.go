package table

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const rowA = `{"kind":"A","variant":"%s","split":"hand","source":"grammar","state":"todo","reason":"","template":"","implicit_calls":[],"fresh_process":false}`

func rowJSON(kind, variant string) string {
	return strings.Replace(strings.Replace(rowA, `"A"`, `"`+kind+`"`, 1), "%s", variant, 1)
}

func dirWith(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadDirSorts(t *testing.T) {
	dir := dirWith(t, map[string]string{
		"B.json": "[" + rowJSON("B", "-") + "]",
		"A.json": "[" + rowJSON("A", "y") + "," + rowJSON("A", "x") + "]",
	})
	rows, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range rows {
		ids = append(ids, r.ID())
	}
	if got := strings.Join(ids, " "); got != "A#x A#y B" {
		t.Errorf("order: %s", got)
	}
}

func TestLoadDirRejects(t *testing.T) {
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
	}{
		"name does not match kind": {map[string]string{"A.json": "[" + rowJSON("B", "-") + "]"}, "file name says"},
		"kind in two files":        {map[string]string{"A.json": "[" + rowJSON("A", "-") + "]", "B.json": "[" + rowJSON("A", "-") + "]"}, "is also in"},
		"two kinds in one file":    {map[string]string{"A.json": "[" + rowJSON("A", "x") + "," + rowJSON("B", "-") + "]"}, "file name says"},
		"stray file":               {map[string]string{"A.json": "[" + rowJSON("A", "-") + "]", "notes.txt": "x"}, "stray entry"},
		"stray directory":          {map[string]string{"A.json": "[" + rowJSON("A", "-") + "]", "sub/B.json": "[]"}, "stray entry"},
		"bad json":                 {map[string]string{"A.json": "{"}, "A.json"},
	} {
		if _, err := LoadDir(dirWith(t, tc.files)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
	}
	if _, err := LoadDir(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("a missing rows directory must be an error")
	}
}

func meaningJSON(row string) string {
	return `{"row":"` + row + `","slots":["A","SINK"],"control":"A","body":["x"],"flows":[]}`
}

func TestLoadMeaningDir(t *testing.T) {
	if ms, err := LoadMeaningDir(filepath.Join(t.TempDir(), "none")); err != nil || ms != nil {
		t.Errorf("a missing directory is an empty table: %v %v", ms, err)
	}
	dir := dirWith(t, map[string]string{
		"B.json": "[" + meaningJSON("B#b") + "]",
		"A.json": "[" + meaningJSON("A#y") + "," + meaningJSON("A#x") + "]",
	})
	ms, err := LoadMeaningDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 3 || ms[0].Row != "A#x" || ms[1].Row != "A#y" || ms[2].Row != "B#b" {
		t.Errorf("order: %+v", ms)
	}
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
	}{
		"name does not match kind": {map[string]string{"A.json": "[" + meaningJSON("B#b") + "]"}, "file name says"},
		"kind in two files":        {map[string]string{"A.json": "[" + meaningJSON("A#x") + "]", "B.json": "[" + meaningJSON("A#y") + "]"}, "is also in"},
		"stray file":               {map[string]string{"README.md": "x"}, "stray entry"},
	} {
		if _, err := LoadMeaningDir(dirWith(t, tc.files)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
	}
}

func TestCheckFlowReasons(t *testing.T) {
	rows := []Row{
		{Kind: "A", Variant: "-", State: "template"},
		{Kind: "B", Variant: "-", State: "template", FlowReason: "todo"},
		{Kind: "C", Variant: "-", State: "template", FlowReason: "todo"},
		{Kind: "D", Variant: "-", State: "n/a", Reason: "x"},
		{Kind: "E", Variant: "-", State: "template"},
		{Kind: "F", Variant: "-", State: "todo"},
	}
	ms := []Meaning{{Row: "B"}, {Row: "E"}, {Row: "Z"}}
	got := strings.Join(CheckFlowReasons(rows, ms), "\n")
	want := "A: no meaning entry and no flow_reason\nB: has a meaning entry and no flow truth reason is allowed\nZ: meaning entry of a row that is not in the table"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// A Rust kind has slashes (a Reference id): its file name has "__" for each, and LoadDir reads it back.
func TestLoadDirSlashKind(t *testing.T) {
	const kind = "expressions/if-expr.IfExpression"
	dir := dirWith(t, map[string]string{"expressions__if-expr.IfExpression.json": "[" + rowJSON(kind, "-") + "]"})
	rows, err := LoadDir(dir)
	if err != nil || len(rows) != 1 || rows[0].Kind != kind {
		t.Fatalf("LoadDir: %v, %v", rows, err)
	}
	bad := dirWith(t, map[string]string{"expressions__if-expr.Other.json": "[" + rowJSON(kind, "-") + "]"})
	if _, err := LoadDir(bad); err == nil || !strings.Contains(err.Error(), "the file name says") {
		t.Errorf("LoadDir of a mismatched file: %v", err)
	}
}

func TestCheckFlowSameAs(t *testing.T) {
	rows := []Row{
		{Kind: "A", Variant: "-", State: "template"},
		{Kind: "B", Variant: "x", State: "template", FlowReason: "same-path", FlowSameAs: []string{"A"}},
		{Kind: "C", Variant: "-", State: "template", FlowReason: "same-path"},
		{Kind: "D", Variant: "-", State: "template", FlowReason: "same-path", FlowSameAs: []string{"Nope"}},
		{Kind: "E", Variant: "-", State: "template", FlowReason: "same-path", FlowSameAs: []string{"B#x"}},
		{Kind: "F", Variant: "-", State: "template", FlowReason: "no-value", FlowSameAs: []string{"A"}},
		{Kind: "G", Variant: "-", State: "template", FlowSameAs: []string{"A"}},
	}
	ms := []Meaning{{Row: "A"}}
	got := strings.Join(CheckFlowSameAs(rows, ms, true), "\n")
	want := strings.Join([]string{
		"C: flow_reason same-path and no flow_same_as (name the rows that cover it)",
		"D: flow_same_as names Nope, which is not a row of the table",
		"E: flow_same_as names B#x, which has no value-flow truth",
		`F: flow_same_as on a row whose flow_reason is "no-value", not same-path`,
		`G: flow_same_as on a row whose flow_reason is "", not same-path`,
	}, "\n")
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// rule (a) is off for a language that is not required yet; the others hold
	if got := CheckFlowSameAs(rows, ms, false); strings.Contains(strings.Join(got, "\n"), "C:") || len(got) != 4 {
		t.Errorf("required=false: %v", got)
	}
}
