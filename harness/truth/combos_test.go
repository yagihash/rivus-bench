package truth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// comboRoot is goFlowRoot with the hand-made combo fixture of testdata/combos/ifstmt as combos/go/fixtures/ifstmt. Its main.go is the
// driver that generate wrote for the base fixture; combo.json is edited by edit, if not nil.
func comboRoot(t *testing.T, edit func(string) string) string {
	t.Helper()
	root := goFlowRoot(t, goFlowEntry)
	dir := filepath.Join(root, "combos", "go", "fixtures", "ifstmt")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	put := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("main.go", read(filepath.Join(root, "fixtures", "go", "ifstmt", "main.go")))
	put("fixture.go", read("testdata/combos/ifstmt/fixture.go"))
	rec := read("testdata/combos/ifstmt/combo.json")
	if edit != nil {
		rec = edit(rec)
	}
	put(ComboFile, rec)
	return root
}

func takeCombos(t *testing.T, root string) (map[string][]byte, error) {
	t.Helper()
	l, err := ComboLang(GoLang)
	if err != nil {
		t.Fatal(err)
	}
	return TakeCombos(root, l, TakeOptions{})
}

// The combo fixture takes twice with the same result; the flow rows have ctx, combo and hops, the calls come from the flow runs.
func TestTakeCombos(t *testing.T) {
	root := comboRoot(t, nil)
	files, err := takeCombos(t, root)
	if err != nil {
		t.Fatal(err)
	}
	again, err := takeCombos(t, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(files, again); err != nil {
		t.Error(err)
	}
	flow, calls := string(files["ifstmt.flow.jsonl"]), string(files["ifstmt.calls.jsonl"])
	for _, w := range []string{
		`"combo":"go-ifstmt@iface"`, `"ctx":"closure"`, `"id":"then--call"`, `"id":"ctrl-1--call"`, `"flow":false`,
		`"sink":"fixture.go:45:2"`, `"edge":"dispatch"`, `"source":"fixture.go:49:7"`,
	} {
		if !strings.Contains(flow, w) {
			t.Errorf("flow lines lack %s:\n%s", w, flow)
		}
	}
	for _, w := range []string{
		`"callee":"fixture.go:9:6 ctxCall"`, `"callee":"fixture.go:40:16 ctxImpl.Run"`, `"callee":"fixture.go:56:8 func-lit"`, `"combo":"go-ifstmt@call"`,
	} {
		if !strings.Contains(calls, w) {
			t.Errorf("calls lines lack %s:\n%s", w, calls)
		}
	}
	if strings.Contains(calls, "flow_then") {
		t.Errorf("a variant, called by the runtime, is in the calls:\n%s", calls)
	}
	if err := WriteCombos(root, "go", files); err != nil {
		t.Fatal(err)
	}
	if errs := CheckComboFiles(root, "go"); len(errs) > 0 {
		t.Errorf("check of the written files: %v", errs)
	}
}

// A hop whose (site, callee) no run saw fails the take, and so does a recorded sink that is not a call of the sink.
func TestTakeCombosHopCheck(t *testing.T) {
	for name, c := range map[string]struct{ from, to, want string }{
		"callee": {`"callee": "fixture.go:40:16 ctxImpl.Run"},
           {"edge": "dispatch"`, `"callee": "fixture.go:40:16 ctxImpl.Gone"},
           {"edge": "dispatch"`, "the arg-param hop (fixture.go:51:2, fixture.go:40:16 ctxImpl.Gone) is not a call the runs saw"},
		"site": {`"site": "fixture.go:63:2"`, `"site": "fixture.go:62:2"`, "the closure-call hop (fixture.go:62:2"},
		"sink": {`"sink": "fixture.go:14:2"`, `"sink": "fixture.go:13:2"`, "is not a call of sink"},
	} {
		root := comboRoot(t, func(s string) string {
			if !strings.Contains(s, c.from) {
				t.Fatalf("%s: combo.json lacks %q", name, c.from)
			}
			return strings.Replace(s, c.from, c.to, 1)
		})
		if _, err := takeCombos(t, root); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want an error with %q, got %v", name, c.want, err)
		}
	}
}
