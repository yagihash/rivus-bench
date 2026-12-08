package combos

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The counts of docs/G14-PLAN.md §2.3, as measured by the classifier on the representatives.
func TestReturnFormCounts(t *testing.T) {
	want := map[string]map[Form]int{
		"go":   {FormT: 164},
		"dart": {FormT: 201, FormV: 11},
		"rust": {FormT: 202, FormV: 16, FormX: 14},
	}
	for lang, w := range want {
		forms, err := ReturnForms(repoRoot, lang)
		if err != nil {
			t.Fatal(err)
		}
		got := map[Form]int{}
		for _, f := range forms {
			got[f]++
		}
		if !reflect.DeepEqual(got, w) {
			t.Errorf("%s: forms %v, want %v", lang, got, w)
		}
		if errs := CheckReturn(repoRoot, lang); len(errs) > 0 {
			t.Errorf("%s: %v", lang, errs)
		}
	}
}

func TestRewriteBody(t *testing.T) {
	cases := []struct {
		lang string
		body []string
		want Rewritten
	}{
		{"go", []string{"x := ctxSrc + 1", "sink(x)"}, Rewritten{FormT, "", []string{"x := ctxSrc + 1"}, "x"}},
		{"dart", []string{"final x = f(a, b);", "sink(x);"}, Rewritten{FormT, "", []string{"final x = f(a, b);"}, "x"}},
		{"rust", []string{"let x = ctx_src;", "sink(x);"}, Rewritten{FormT, "", []string{"let x = ctx_src;"}, "x"}},
		{"go", []string{"if ctxSrc > 0 {", "\tsink(ctxSrc)", "}"}, Rewritten{FormV, "ctxRes := 0", []string{"if ctxSrc > 0 {", "\tctxRes = ctxSrc", "}"}, "ctxRes"}},
		{"dart", []string{"if (a case 1) {", "  sink(v);", "}"}, Rewritten{FormV, "var ctxRes = 0;", []string{"if (a case 1) {", "  ctxRes = v;", "}"}, "ctxRes"}},
		{"rust", []string{"sink(g(1));", "let _ = &c;"}, Rewritten{FormV, "#[allow(unused_assignments)] let mut ctx_res: i64 = 0;", []string{"ctx_res = g(1);", "let _ = &c;"}, "ctx_res"}},
		{"rust", []string{"fn rec(v: i64) {", "    sink(v);", "}", "rec(ctx_src);"}, Rewritten{Form: FormX, Body: []string{"fn rec(v: i64) {", "    sink(v);", "}", "rec(ctx_src);"}}},
	}
	for _, c := range cases {
		got, err := RewriteBody(c.lang, c.body)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q: %+v, %v; want %+v", c.lang, c.body, got, err, c.want)
		}
	}
	if _, err := RewriteBody("go", []string{"sink(1)", "sink(2)"}); err == nil || !strings.Contains(err.Error(), "two") {
		t.Errorf("two sinks: %v", err)
	}
}

// The forms of the committed representatives are all T or V, or n/a. This reads the tree only: GenerateReturn rewrites
// combos/go/return, which a test must not do to the committed tree (the other tests read it at the same time).
func TestReturnFormsOfCommittedTree(t *testing.T) {
	for _, lang := range []string{"go", "dart", "rust"} {
		if errs := CheckReturn(repoRoot, lang); len(errs) > 0 {
			t.Errorf("%s: %v", lang, errs)
		}
	}
}

func TestLoadRetTemplate(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "templates", "go", "combos", "ret")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	text := "func f(ctxSrc int) int {\n\t{BODY}\n\treturn {RET}\n}\n"
	os.WriteFile(filepath.Join(dir, "call.tmpl"), []byte(text), 0o644)
	os.WriteFile(filepath.Join(dir, "bad.tmpl"), []byte("func f() {\n\t{BODY}\n}\n"), 0o644)
	tm, err := LoadRetTemplate(root, "go", "call")
	if err != nil {
		t.Fatal(err)
	}
	p, err := tm.Place(map[string]string{"RET": "ctxRes"}, []string{"x := 1"}, "ctxRes := 0")
	if err != nil || !strings.Contains(strings.Join(p.Lines, "\n"), "\tctxRes := 0\n\tx := 1\n\treturn ctxRes") {
		t.Errorf("%v %q", err, p.Lines)
	}
	if _, err := LoadRetTemplate(root, "go", "bad"); err == nil {
		t.Error("a template without {RET} loaded")
	}
}

// combos/<lang>/return/_meta.json lists exactly the contexts that the return direction generates.
func TestReturnMetaContexts(t *testing.T) {
	for _, lang := range []string{"go", "dart"} {
		data, err := os.ReadFile(filepath.Join(repoRoot, "combos", lang, "return", "_meta.json"))
		if err != nil {
			if len(retTemplateContexts(repoRoot, lang)) == 0 {
				continue // no return templates, no _meta.json
			}
			t.Errorf("%s: has return templates but %v", lang, err)
			continue
		}
		var m struct {
			Contexts []string `json:"contexts"`
		}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		if want := retTemplateContexts(repoRoot, lang); !reflect.DeepEqual(m.Contexts, want) {
			t.Errorf("%s: _meta.json contexts %v, the generated contexts %v", lang, m.Contexts, want)
		}
	}
}
