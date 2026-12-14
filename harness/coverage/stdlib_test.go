package coverage

import (
	"strings"
	"testing"
)

const stdTable = `[{"row":"strings.ToUpper@s","std":"strings.ToUpper","pkg":"strings","kind":"strings","slots":["S","U","SINK"],"control":"U",
"body":["sink(strings.ToUpper({S}))"],"flows":[{"id":"up","from":"S","to":"SINK","via":"std-call","carry":"whole"}]},
{"row":"strings.Index@s","std":"strings.Index","pkg":"strings","kind":"strings","slots":["S","U","SINK"],"control":"U",
"body":["sink(strings.Index({S}, \"a\"))"],"flows":[{"id":"idx","from":"S","to":"SINK","via":"std-call","carry":"derived"}]}]`

func stdRoot(t *testing.T) string {
	root := t.TempDir()
	writeFile(t, root, "templates/go/stdlib/strings.json", stdTable)
	writeFile(t, root, "templates/go/stdlib/na.json", `{"strings--strings.NoSuch": "n/a: the language has none"}`)
	writeFile(t, root, "templates/go/stdlib/todo.json", `{"strings--strings.Fields": "the probe cannot take it", "strings--strings.ToUpper": "ignored: it has truth"}`)
	writeFile(t, root, "stdlib/go/_meta.json", "{}")
	writeFile(t, root, "stdlib/go/truth/strings.flow.jsonl",
		`{"id":"go-stdlib-strings.ToUpper@s","std_func":"strings.ToUpper","carry":"whole","flow":true}`+"\n")
	return root
}

func TestStdlibCells(t *testing.T) {
	root := stdRoot(t)
	sum, err := BuildSummary(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range sum.Stdlib["go"].Rows {
		got = append(got, r.ID+"="+r.State+"/"+r.Carry+"/"+r.Reason)
	}
	want := "go-std-strings--strings.Fields=todo//the probe cannot take it,go-std-strings--strings.Index=todo//no truth taken," +
		"go-std-strings--strings.NoSuch=n/a//the language has none,go-std-strings--strings.ToUpper=template/whole/"
	if strings.Join(got, ",") != want {
		t.Errorf("cells %v", got)
	}
	if k := sum.Stdlib["go"].Kinds[0]; k.Cells != 4 || k.Carry["whole"] != 1 {
		t.Errorf("kind %+v", k)
	}
	md := stdlibSection(sum)
	if !strings.Contains(md, "## Standard library (G16)") || !strings.Contains(md, "whole 1, part 0, derived 0, none 0") {
		t.Errorf("section:\n%s", md)
	}
	page, err := HTML(sum)
	if err != nil || !strings.Contains(string(page), `id="go-std-strings--strings.ToUpper"`) {
		t.Errorf("site: %v", err)
	}
}

func TestStdlibAbsent(t *testing.T) {
	sum := progSummary(t, "testdata")
	if sum.Stdlib != nil || stdlibSection(sum) != "" {
		t.Error("stdlib written without a tree")
	}
	js, _ := RenderJSON("testdata")
	if strings.Contains(string(js), `"stdlib"`) {
		t.Error("stdlib key without a tree")
	}
}

func TestStdlibKeyOfNoKind(t *testing.T) {
	root := stdRoot(t)
	writeFile(t, root, "templates/go/stdlib/todo.json", `{"stringz--strings.Fields": "typo in the kind"}`)
	if _, err := BuildSummary(root); err == nil || !strings.Contains(err.Error(), "stringz--strings.Fields") {
		t.Errorf("a key of no kind was accepted: %v", err)
	}
}
