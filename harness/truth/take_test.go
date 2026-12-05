package truth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// TestMapBack: a call site after text the wrapper added on its line is reported at the
// column of the committed fixture; calls on other lines, the driver's call and a Go call
// without a column stay as they are.
func TestMapBack(t *testing.T) {
	_, m, err := wrap.Apply([]byte("int f() => g(1);\nint h() => 2;\n"), []wrap.Edit{{Line: 1, Off: 11, Text: "px(p('f'), () => "}, {Line: 1, Off: 15, Text: ")"}})
	if err != nil {
		t.Fatal(err)
	}
	runs := []rt.Run{{Calls: []rt.Call{
		{File: "fixture.dart", Line: 1, Col: 12 + len("px(p('f'), () => "), Callee: "g"},
		{File: "fixture.dart", Line: 2, Col: 5, Callee: "h"},
		{File: "fixture.go", Line: 1, Col: 0, Callee: "k"},
		{Callee: "main"},
	}}}
	if err := MapBack(runs, m); err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, c := range runs[0].Calls {
		got = append(got, c.Col)
	}
	if want := []int{12, 5, 0, 0}; len(got) != 4 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Errorf("cols %v, want %v", got, want)
	}
	runs[0].Calls[0].Col = 13 // inside the added text
	if MapBack(runs, m) == nil {
		t.Error("a column inside the wrapper's text was mapped")
	}
	if err := MapBack(runs, nil); err != nil {
		t.Error(err)
	}
}

func TestCheckReady(t *testing.T) {
	cs := []Choice{{Site: "fixture.go:13:2", Possible: []int{1, 2}}}
	run := func(n ...int) []rt.Run { return []rt.Run{{Chose: n}} }
	if err := CheckReady("x", cs, run(1, 2)); err != nil {
		t.Error(err)
	}
	if err := CheckReady("x", cs, run(1, 3)); err == nil || !strings.Contains(err.Error(), "case 3") {
		t.Errorf("a case outside the ready set: %v", err)
	}
	if err := CheckReady("x", cs, run()); err == nil {
		t.Error("no recorded choice must fail")
	}
	if err := CheckReady("x", nil, run()); err != nil {
		t.Errorf("no ready set, no check: %v", err)
	}
}

func TestChoices(t *testing.T) {
	src := "package main\n\nfunc f() {rt.P(\"fixture.go:3:6 f\")\n\tselect {\n\tdefault:\n\t}\n}\n"
	fid, cs, err := Choices(GoLang, src, table.Row{Ready: []int{2, 1}})
	if err != nil || fid != "fixture.go:3:6 f" || len(cs) != 1 || cs[0].Site != "fixture.go:4:2" || cs[0].Possible[0] != 1 || cs[0].Possible[1] != 2 {
		t.Errorf("choices: %v %v %v", fid, cs, err)
	}
	if _, cs, err := Choices(GoLang, src, table.Row{}); cs != nil || err != nil {
		t.Errorf("no ready set, no choices: %v %v", cs, err)
	}
	if _, _, err := Choices(DartLang, src, table.Row{Ready: []int{1}}); err == nil {
		t.Error("a language with no select must fail")
	}
}

func TestKeepCommitted(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "truth", "rust")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.cfg.jsonl"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	if err := keepCommitted(root, "rust", "a", files); err != nil {
		t.Fatal(err)
	}
	if string(files["a.cfg.jsonl"]) != "x\n" || len(files) != 1 {
		t.Errorf("files = %v: the committed file is kept, the missing ones are not made up", files)
	}
	if err := keepCommitted(root, "rust", "none", files); err != nil || len(files) != 1 {
		t.Errorf("a fixture with no committed truth: %v %v", err, files)
	}
}

func TestSelectIDs(t *testing.T) {
	ids := []string{"a--one", "a--two", "b--one"}
	got, err := selectIDs(ids, SplitOnly(" a--*, b--one,"))
	if err != nil || !got[0] || !got[1] || !got[2] {
		t.Errorf("a--* and b--one: %v %v", got, err)
	}
	got, err = selectIDs(ids, []string{"*--one"})
	if err != nil || !got[0] || got[1] || !got[2] {
		t.Errorf("*--one: %v %v", got, err)
	}
	if _, err := selectIDs(ids, []string{"zzz*"}); err == nil || !strings.Contains(err.Error(), "no fixture matches") {
		t.Errorf("nothing matches must fail: %v", err)
	}
	if _, err := selectIDs(ids, []string{"a[--"}); err == nil {
		t.Error("a malformed glob must fail")
	}
}
