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
	} {
		if _, err := LoadMeaningDir(dirWith(t, tc.files)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
	}
}

func TestKindFilesAllowlist(t *testing.T) {
	files := map[string]string{
		"A.json":             "[" + rowJSON("A", "-") + "]",
		"Foo.json":           "[" + rowJSON("Foo", "-") + "]",
		".claude/.cc-writes": "x",
		".DS_Store":          "x",
		"sub/B.json":         "[]",
		"README.md":          "x",
		".hidden.json":       "x",
	}
	rows, err := LoadDir(dirWith(t, files))
	if err != nil || len(rows) != 2 || rows[1].Kind != "Foo" {
		t.Errorf("LoadDir: %v %v", rows, err)
	}
	mfiles := map[string]string{"A.json": "[" + meaningJSON("A#x") + "]", ".claude/.cc-writes": "x", "README.md": "x", "sub/B.json": "[]"}
	if ms, err := LoadMeaningDir(dirWith(t, mfiles)); err != nil || len(ms) != 1 {
		t.Errorf("LoadMeaningDir: %v %v", ms, err)
	}
}

// A misnamed kind file is an error: its rows would be dropped silently. Other files stay ignored.
func TestMisnamedKindFileIsError(t *testing.T) {
	for _, name := range []string{"Foo.jsn", "1Foo.json", "Foo!.json", "Foo.JSON"} {
		dir := dirWith(t, map[string]string{"A.json": "[" + rowJSON("A", "-") + "]", name: "[]"})
		if _, err := LoadDir(dir); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: LoadDir error %v", name, err)
		}
	}
	dir := dirWith(t, map[string]string{"A.json": "[" + rowJSON("A", "-") + "]", "README.md": "x", ".DS_Store": "x", ".hidden.json": "x"})
	if _, err := LoadDir(dir); err != nil {
		t.Errorf("ignored files: %v", err)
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
		{Kind: "G", Variant: "-", State: "template", FlowReason: "no-value"},
		{Kind: "H", Variant: "-", State: "template", FlowReason: "same-path", Reason: "the path of A"},
		{Kind: "I", Variant: "-", State: "template", FlowReason: "same-path"},
	}
	ms := []Meaning{{Row: "B"}, {Row: "E"}, {Row: "Z"}}
	got := strings.Join(CheckFlowReasons(rows, ms), "\n")
	want := "A: no meaning entry and no flow_reason\nB: has a meaning entry and no flow truth reason is allowed\nG: flow_reason no-value without a reason text\nI: flow_reason same-path without a reason text\nZ: meaning entry of a row that is not in the table"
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
		{Kind: "B", Variant: "v", State: "template", FlowReason: "same-path", FlowSameAs: []string{"A"}},
		{Kind: "C", Variant: "-", State: "template", FlowReason: "same-path"},
		{Kind: "D", Variant: "-", State: "template", FlowReason: "same-path", FlowSameAs: []string{"Nope"}},
		{Kind: "E", Variant: "-", State: "template", FlowReason: "same-path", FlowSameAs: []string{"C"}},
		{Kind: "F", Variant: "-", State: "template", FlowReason: "no-value", FlowSameAs: []string{"A"}},
		{Kind: "G", Variant: "-", State: "template", FlowReason: "same-path", FlowSameAs: []string{"A", "A"}},
	}
	errs := CheckFlowSameAs(rows, []Meaning{{Row: "A"}})
	wantErrs := "C: same-path row without flow_same_as\n" +
		"D: flow_same_as names Nope, which is not a row of this language\n" +
		"E: flow_same_as names C, which has no meaning entry\n" +
		"F: flow_same_as on a row whose flow_reason is not same-path\n" +
		"G: flow_same_as names A more than once"
	if got := strings.Join(errs, "\n"); got != wantErrs {
		t.Errorf("errors:\n%s\nwant:\n%s", got, wantErrs)
	}
}
