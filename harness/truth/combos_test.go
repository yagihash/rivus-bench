package truth

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/combos"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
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

const dartComboEntry = `[{"row": "IfStatement", "slots": ["A", "B", "U", "SINK"], "control": "U",
  "body": ["var u = {U};", "var x = {B};", "var a = {A};", "if (d()) {", "  x = a;", "}", "{SINK}(x);", "u.toString();"],
  "flows": [{"id": "then", "from": "A", "to": "SINK", "via": "assign", "implicit": false}]}]`

// dartComboRoot is dartFlowRoot with the hand-made Dart combo fixture of testdata/combos_dart/ifstatement (a part file and a second
// library in carrier/) as combos/dart/fixtures/ifstatement; edit changes the text of a file of it (name -> text), if not nil.
func dartComboRoot(t *testing.T, edit func(name, text string) string) string {
	t.Helper()
	root := dartFlowRoot(t, dartComboEntry)
	src := "testdata/combos_dart/ifstatement"
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if edit != nil {
			b = []byte(edit(filepath.ToSlash(rel), string(b)))
		}
		dst := filepath.Join(root, "combos", "dart", "fixtures", "ifstatement", rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func takeDartCombos(t *testing.T, root string) (map[string][]byte, error) {
	t.Helper()
	l, err := ComboLang(DartLang)
	if err != nil {
		t.Fatal(err)
	}
	return TakeCombos(root, l, TakeOptions{})
}

// A Dart combo fixture with a part file and a second library takes twice with the same result; the callees and the sites of the other
// files carry their paths, and the columns are those of the committed files (the wrapper moved them).
func TestTakeDartCombos(t *testing.T) {
	root := dartComboRoot(t, nil)
	files, err := takeDartCombos(t, root)
	if err != nil {
		t.Fatal(err)
	}
	again, err := takeDartCombos(t, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(files, again); err != nil {
		t.Error(err)
	}
	flow, calls := string(files["ifstatement.flow.jsonl"]), string(files["ifstatement.calls.jsonl"])
	for _, w := range []string{
		`"combo":"dart-ifstatement@pkg"`, `"ctx":"file"`, `"id":"then--file"`, `"id":"ctrl-1--pkg"`, `"flow":false`,
		`"sink":"carrier/carrier.dart:9:3"`, `"sink":"fixture_part.dart:9:3"`, `"edge":"arg-param"`, `"source":"fixture.dart:13:13"`,
	} {
		if !strings.Contains(flow, w) {
			t.Errorf("flow lines lack %s:\n%s", w, flow)
		}
	}
	for _, w := range []string{
		`"callee":"fixture_part.dart:3:6 ctxFile","combo":"dart-ifstatement@file"`, `"callee":"carrier/carrier.dart:3:6 ctxPkg"`,
		`"site":"fixture.dart:14:3"`, `"site":"fixture.dart:26:3"`,
	} {
		if !strings.Contains(calls, w) {
			t.Errorf("calls lines lack %s:\n%s", w, calls)
		}
	}
	if strings.Contains(calls, "flow_then") {
		t.Errorf("a variant, called by the runtime, is in the calls:\n%s", calls)
	}
	if err := WriteCombos(root, "dart", files); err != nil {
		t.Fatal(err)
	}
	if errs := CheckComboFiles(root, "dart"); len(errs) > 0 {
		t.Errorf("check of the written files: %v", errs)
	}
}

// The hop check holds for a callee in another library, and a call from a file that the driver does not list is not read as the fixture's.
func TestTakeDartCombosHopCheck(t *testing.T) {
	root := dartComboRoot(t, func(name, text string) string {
		if name == "combo.json" {
			return strings.Replace(text, "carrier/carrier.dart:3:6 ctxPkg", "carrier/carrier.dart:3:6 ctxGone", 1)
		}
		return text
	})
	if _, err := takeDartCombos(t, root); err == nil || !strings.Contains(err.Error(), "the arg-param hop (fixture.dart:26:3, carrier/carrier.dart:3:6 ctxGone) is not a call the runs saw") {
		t.Errorf("want the hop reported, got %v", err)
	}
}

const rustComboEntry = `[{"row": "K#one", "slots": ["A", "B", "U", "SINK"], "control": "U",
  "body": ["let u = {U};", "let mut x = {B};", "let a = {A};", "if d() {", "    x = a;", "}", "{SINK}(x);", "let _k = &u;"],
  "flows": [{"id": "then", "from": "A", "to": "SINK", "via": "assign", "implicit": false}]}]`

// rustComboRoot is a Rust take root with the hand-made combo fixture of testdata/combos_rust/k--one (a module file carrier.rs and the
// crate ext/, which share the runtime crate) as combos/rust/fixtures/k--one; its main.rs takes the runtime from that crate, as generate
// writes it.
// edit changes the text of a file of it (name -> text), if not nil.
func rustComboRoot(t *testing.T, edit func(name, text string) string) string {
	t.Helper()
	root := rustTakeRootMeaning(t, rustStringTmpl, rustComboEntry)
	src := "testdata/combos_rust/k--one"
	put := func(rel string, b []byte) {
		if edit != nil {
			b = []byte(edit(rel, string(b)))
		}
		dst := filepath.Join(root, "combos", "rust", "fixtures", "k--one", rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(src, p)
		put(filepath.ToSlash(rel), b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func takeRustCombos(t *testing.T, root string) (map[string][]byte, error) {
	t.Helper()
	l, err := ComboLang(RustLang)
	if err != nil {
		t.Fatal(err)
	}
	return TakeCombos(root, l, TakeOptions{Only: []string{"k--one"}})
}

// A Rust combo fixture with a module file and the crate ext/ (both calling the one runtime) takes twice with the same result; the
// callees and the sites of the other files carry their paths.
func TestTakeRustCombos(t *testing.T) {
	root := rustComboRoot(t, nil)
	files, err := takeRustCombos(t, root)
	if err != nil {
		t.Fatal(err)
	}
	again, err := takeRustCombos(t, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(files, again); err != nil {
		t.Error(err)
	}
	flow, calls := string(files["k--one.flow.jsonl"]), string(files["k--one.calls.jsonl"])
	for _, w := range []string{
		`"combo":"rust-k--one@pkg"`, `"ctx":"file"`, `"id":"then--file"`, `"id":"ctrl-1--pkg"`, `"flow":false`,
		`"sink":"ext/src/lib.rs:10:5"`, `"sink":"carrier.rs:10:5"`, `"edge":"arg-param"`,
	} {
		if !strings.Contains(flow, w) {
			t.Errorf("flow lines lack %s:\n%s", w, flow)
		}
	}
	for _, w := range []string{
		`"callee":"carrier.rs:3:8 ctx_file","combo":"rust-k--one@file"`, `"callee":"ext/src/lib.rs:3:8 ctx_pkg"`,
		`"site":"fixture.rs:14:5"`, `"site":"fixture.rs:26:5"`,
	} {
		if !strings.Contains(calls, w) {
			t.Errorf("calls lines lack %s:\n%s", w, calls)
		}
	}
	if strings.Contains(calls, "flow_then") {
		t.Errorf("a variant, called by the runtime, is in the calls:\n%s", calls)
	}
	if err := WriteCombos(root, "rust", files); err != nil {
		t.Fatal(err)
	}
	if errs := CheckComboFiles(root, "rust"); len(errs) > 0 {
		t.Errorf("check of the written files: %v", errs)
	}
}

// A hop to a function the runs never called fails the take, for a function of the module file and of the crate alike.
func TestTakeRustCombosHopCheck(t *testing.T) {
	for _, c := range []struct{ from, to, hop string }{
		{"ext/src/lib.rs:3:8 ctx_pkg\"", "ext/src/lib.rs:3:8 ctx_gone\"", "(fixture.rs:26:5, ext/src/lib.rs:3:8 ctx_gone)"},
		{"carrier.rs:3:8 ctx_file\"", "carrier.rs:3:8 ctx_gone\"", "(fixture.rs:14:5, carrier.rs:3:8 ctx_gone)"},
	} {
		root := rustComboRoot(t, func(name, text string) string {
			return strings.Replace(text, map[bool]string{true: c.from}[name == "combo.json"], map[bool]string{true: c.to}[name == "combo.json"], 1)
		})
		if _, err := takeRustCombos(t, root); err == nil || !strings.Contains(err.Error(), "the arg-param hop "+c.hop+" is not a call the runs saw") {
			t.Errorf("want the hop %s reported, got %v", c.hop, err)
		}
	}
}

// The manifest depends on the runtime crate, so a main.rs with the runtime as a module too fails the take: the fixture and ext/ would
// have a runtime each.
func TestTakeRustCombosModuleRuntime(t *testing.T) {
	root := rustComboRoot(t, func(name, text string) string {
		if name != "main.rs" {
			return text
		}
		return strings.Replace(text, "pub use rivus_bench_rt::rt;", "#[path = \"../../../harness/rt/rust/src/rt.rs\"]\n#[allow(dead_code)]\nmod rt;", 1)
	})
	if _, err := takeRustCombos(t, root); err == nil || !strings.Contains(err.Error(), "so main.rs must have `pub use rivus_bench_rt::rt;`") {
		t.Errorf("want the module form refused, got %v", err)
	}
}

// The implicit_calls of the base row describe its template part fixture(), which a combo fixture does not have: a base row that lists
// some does not fail the take of a combo fixture with "listed but not observed".
func TestTakeCombosIgnoresBaseImplicitCalls(t *testing.T) {
	root := comboRoot(t, nil)
	p := filepath.Join(root, "templates", "go", "rows", "IfStmt.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(b), `"implicit_calls": []`, `"implicit_calls": ["defer"]`, 1)
	if s == string(b) {
		t.Fatal("the base row has no implicit_calls to edit")
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := takeCombos(t, root); err != nil {
		t.Errorf("the base row's implicit_calls reached the combo take: %v", err)
	}
}

// comboWithDefer is comboRoot whose ctxCtrl also defers a fixture function in place of its `_ = src`: an observed implicit call.
func comboWithDefer(t *testing.T, kinds string) string {
	t.Helper()
	root := comboRoot(t, nil)
	p := filepath.Join(root, "combos", "go", "fixtures", "ifstmt", "fixture.go")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(b), "\t_ = src\n}", "\tdefer deferred()\n}", 1)
	s += fmt.Sprintf("\nfunc deferred() {rt.P(\"fixture.go:%d:6 deferred\")}\n", strings.Count(s, "\n")+2)
	if s == string(b) {
		t.Fatal("no ctxCtrl to edit")
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	p = filepath.Join(root, "templates", "go", "rows", "IfStmt.json")
	if b, err = os.ReadFile(p); err != nil {
		t.Fatal(err)
	}
	s = strings.Replace(string(b), `"implicit_calls": []`, `"implicit_calls": `+kinds, 1)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// An observed implicit call of a combo body resolves with the base row's listed kinds; a listed kind nobody observed does not fail it.
func TestTakeCombosAcceptsObservedImplicitCalls(t *testing.T) {
	root := comboWithDefer(t, `["defer", "go"]`)
	files, err := takeCombos(t, root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(files["ifstmt.calls.jsonl"]), `"kind":"defer"`) {
		t.Errorf("the deferred call is not in the calls:\n%s", files["ifstmt.calls.jsonl"])
	}
	// without the kind listed, the same implicit call is rejected
	if _, err := takeCombos(t, comboWithDefer(t, `[]`)); err == nil || !strings.Contains(err.Error(), "no construct of a listed implicit_calls kind") {
		t.Errorf("want the unlisted implicit call rejected, got %v", err)
	}
}

// A combos fixture whose base row has an `arch` of another machine is not taken: its committed files stay and CI takes it; one of this
// machine is taken as any other.
func TestTakeRustCombosArch(t *testing.T) {
	other := "x86_64"
	if table.HostArch() == other {
		other = "aarch64"
	}
	for _, c := range []struct {
		arch  string
		taken bool
	}{{other, false}, {table.HostArch(), true}} {
		root := rustComboRoot(t, nil)
		rows := filepath.Join(root, "templates", "rust", "rows", "K.json")
		b, err := os.ReadFile(rows)
		if err != nil {
			t.Fatal(err)
		}
		edited := strings.Replace(string(b), `"template":"k.tmpl"`, `"template":"k.tmpl","arch":"`+c.arch+`"`, 2)
		if err := os.WriteFile(rows, []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
		dir := ComboDir(root, "rust")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "k--one.flow.jsonl"), []byte("committed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		l, err := ComboLang(RustLang)
		if err != nil {
			t.Fatal(err)
		}
		var st TakeStats
		files, err := TakeCombos(root, l, TakeOptions{Only: []string{"k--one"}, Stats: &st})
		if err != nil {
			t.Fatalf("arch %s: %v", c.arch, err)
		}
		if got := string(files["k--one.flow.jsonl"]) != "committed\n"; got != c.taken || (st.Taken == 1) != c.taken || (st.Left == 1) == c.taken {
			t.Errorf("arch %s: taken %v, stats %+v", c.arch, got, st)
		}
	}
}

// retRoot is goFlowRoot with the hand-made return-direction fixture of testdata/combos_ret/ifstmt as combos/go/return/fixtures/ifstmt;
// edit changes the text of fixture.go and combo.json (name -> text), if not nil.
func retRoot(t *testing.T, edit func(name, text string) string) string {
	t.Helper()
	root := goFlowRoot(t, goFlowEntry)
	dir := filepath.Join(root, "combos", "go", "return", "fixtures", "ifstmt")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "fixtures", "go", "ifstmt", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"main.go": string(b)}
	for _, n := range []string{"fixture.go", ComboFile} {
		b, err := os.ReadFile(filepath.Join("testdata", "combos_ret", "ifstmt", n))
		if err != nil {
			t.Fatal(err)
		}
		files[n] = string(b)
		if edit != nil {
			files[n] = edit(n, files[n])
		}
	}
	for n, s := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func takeRet(t *testing.T, root string) (map[string][]byte, error) {
	t.Helper()
	l, err := ComboRetLang(GoLang)
	if err != nil {
		t.Fatal(err)
	}
	return TakeCombosRet(root, l, TakeOptions{})
}

func replaceIn(t *testing.T, file, from, to string) func(string, string) string {
	return func(name, s string) string {
		if name != file {
			return s
		}
		if !strings.Contains(s, from) {
			t.Fatalf("%s lacks %q", file, from)
		}
		return strings.Replace(s, from, to, 1)
	}
}

// A return-direction row has dir "ret", the id and combo of a combo row, and the hops ending in return-result.
func TestTakeCombosRet(t *testing.T) {
	root := retRoot(t, nil)
	files, err := takeRet(t, root)
	if err != nil {
		t.Fatal(err)
	}
	flow, calls := string(files["ifstmt.flow.jsonl"]), string(files["ifstmt.calls.jsonl"])
	for _, want := range []string{`"id":"then--call--ret"`, `"combo":"go-ifstmt@call:ret"`, `"dir":"ret"`, `"edge":"return-result"`} {
		if !strings.Contains(flow, want) {
			t.Errorf("flow rows lack %s:\n%s", want, flow)
		}
	}
	if !strings.Contains(calls, `"combo":"go-ifstmt@call:ret"`) || !strings.Contains(calls, `"dir":"ret"`) {
		t.Errorf("calls rows lack combo and dir:\n%s", calls)
	}
	if err := WriteCombosRet(root, "go", files); err != nil {
		t.Fatal(err)
	}
	if errs := CheckComboRetFiles(root, "go"); len(errs) > 0 {
		t.Errorf("check of the written files: %v", errs)
	}
}

// The hop order, the return-result call and the sink-once check each fail the take.
func TestTakeCombosRetChecks(t *testing.T) {
	ret := `,
           {"edge": "return-result", "site": "fixture.go:19:7", "callee": "fixture.go:9:6 ctxCall"}`
	for name, c := range map[string]struct {
		edit func(string, string) string
		want string
	}{
		"order":  {replaceIn(t, ComboFile, `{"edge": "arg-param", "site": "fixture.go:19:7", "callee": "fixture.go:9:6 ctxCall"},`+ret[1:], `{"edge": "arg-param", "site": "fixture.go:19:7", "callee": "fixture.go:9:6 ctxCall"}`), "the hops are [arg-param]"},
		"result": {replaceIn(t, ComboFile, `{"edge": "return-result", "site": "fixture.go:19:7", "callee": "fixture.go:9:6 ctxCall"}`, `{"edge": "return-result", "site": "fixture.go:19:7", "callee": "fixture.go:9:6 ctxGone"}`), "the return-result hop (fixture.go:19:7, fixture.go:9:6 ctxGone) is not a call the runs saw"},
		"twice":  {replaceIn(t, "fixture.go", "sink(ctxCall(s))", "sink(ctxCall(s)); sink(ctxCall(s))"), "the sink is called 2 times in one run"},
	} {
		if _, err := takeRet(t, retRoot(t, c.edit)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want an error with %q, got %v", name, c.want, err)
		}
	}
}

// The G13 set is unchanged: a committed G13 fixture takes to the committed bytes, with no dir and no :ret.
func TestTakeCombosKeepsCommittedG13(t *testing.T) {
	root := filepath.Join("..", "..")
	const id = "assignstmt--assign"
	l, err := ComboLang(GoLang)
	if err != nil {
		t.Fatal(err)
	}
	files, err := TakeCombos(root, l, TakeOptions{Only: []string{id}})
	if err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".flow.jsonl", ".calls.jsonl"} {
		want, err := os.ReadFile(filepath.Join(ComboDir(root, "go"), id+ext))
		if err != nil {
			t.Fatal(err)
		}
		if got := files[id+ext]; string(got) != string(want) || strings.Contains(string(got), `"dir"`) {
			t.Errorf("%s differs from the committed file", id+ext)
		}
	}
}

// G17: check-grammar -set combos-xmod passes with no tree, and wants the ctx xmod or xwork and the combo id of the fixture.
func TestCheckComboXmodFiles(t *testing.T) {
	root := t.TempDir()
	if errs := CheckComboXmodFiles(root, "go"); len(errs) != 0 {
		t.Fatalf("no tree: %v", errs)
	}
	dir := filepath.Join(root, "combos", "go", "xmod", "truth")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	row := func(ctx string) string {
		return `{"combo":"go-f@` + ctx + `","ctx":"` + ctx + `","fixture":"f","flow":true,"func":"a","hops":[],"id":"x--` + ctx + `","implicit":false,"sink":"app/m.go:5:1","source":"app/m.go:3:1","type":"int"}` + "\n"
	}
	write := func(ctx string) {
		if err := os.WriteFile(filepath.Join(dir, "f.flow.jsonl"), []byte(row(ctx)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("xwork")
	if errs := CheckComboXmodFiles(root, "go"); len(errs) != 0 {
		t.Errorf("an xwork row: %v", errs)
	}
	write("pkg")
	if errs := CheckComboXmodFiles(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], "not an xmod context") {
		t.Errorf("a pkg row in the xmod tree: %v", errs)
	}
}

// The committed truth of combos/go/xmod (G17): the check passes, and every position is a path below the fixture's directory, in app/
// (the calls) or lib/ (the callee and the sink).
func TestGoXmodTruthPaths(t *testing.T) {
	if errs := CheckComboXmodFiles("../..", "go"); len(errs) > 0 {
		t.Fatalf("%v", errs)
	}
	files, _ := filepath.Glob("../../combos/go/xmod/truth/*.flow.jsonl")
	if len(files) == 0 {
		t.Skip("no combos/go/xmod truth")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			var r struct {
				Sink, Source string
				Hops         []Hop
			}
			if err := json.Unmarshal([]byte(l), &r); err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(r.Source, "app/fixture.go:") || !strings.HasPrefix(r.Sink, "lib/carrier/carrier.go:") || len(r.Hops) == 0 || len(r.Hops) > 2 ||
				!strings.HasPrefix(r.Hops[0].Site, "app/fixture.go:") || len(r.Hops) == 2 && !strings.HasPrefix(r.Hops[1].Site, "lib/carrier/carrier.go:") || !strings.HasPrefix(r.Hops[0].Callee, "lib/carrier/carrier.go:") {
				t.Errorf("%s: %s", filepath.Base(f), l)
			}
		}
	}
}

// G18: check-grammar -set combos-async passes with no tree; the tree's rows have an async ctx, and `dir` (ret or absent) tells the combo id.
func TestCheckComboAsyncFiles(t *testing.T) {
	root := t.TempDir()
	if errs := CheckComboAsyncFiles(root, "go"); len(errs) != 0 {
		t.Fatalf("no tree: %v", errs)
	}
	dir := filepath.Join(root, "combos", "go", "async", "truth")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	row := func(ctx, combo, extra string) string {
		return `{"combo":"` + combo + `","ctx":"` + ctx + `",` + extra + `"fixture":"f","flow":true,"func":"a","hops":[],"id":"x--` + ctx + `","implicit":false,"sink":"fixture.go:5:1","source":"fixture.go:3:1","type":"int"}` + "\n"
	}
	check := func(lines ...string) []string {
		if err := os.WriteFile(filepath.Join(dir, "f.flow.jsonl"), []byte(strings.Join(lines, "")), 0o644); err != nil {
			t.Fatal(err)
		}
		return CheckComboAsyncFiles(root, "go")
	}
	if errs := check(row("go", "go-f@go", ""), row("chan", "go-f@chan:ret", `"dir":"ret",`)); len(errs) != 0 {
		t.Errorf("both directions: %v", errs)
	}
	if errs := check(row("go", "go-f@go", `"dir":"ret",`)); len(errs) != 1 {
		t.Errorf("a ret row with the argument combo id: %v", errs)
	}
	if errs := check(row("xmod", "go-f@xmod", "")); len(errs) != 1 || !strings.Contains(errs[0], "not one of its contexts") {
		t.Errorf("an xmod row in the async tree: %v", errs)
	}
	n := 0
	for _, l := range []string{"go", "dart", "rust"} {
		for _, c := range combos.AsyncContexts(l) {
			n++
			if !asyncCtxs[c] {
				t.Errorf("%s is not in asyncCtxs", c)
			}
		}
	}
	if n != len(asyncCtxs) {
		t.Errorf("%d async contexts in harness/combos, %d here", n, len(asyncCtxs))
	}
}

// G18: the repeated runs of an async fixture must see the same sink sequences; a differing run, or a failing one, is an error.
func TestCheckRepeat(t *testing.T) {
	obs := FlowObs{"f": {{{1}}, {{2}}}}
	calls := 0
	same := func(string, []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		calls++
		return FlowObs{"f": {{{1}}, {{2}}}}, nil, nil, nil
	}
	if err := checkRepeat(same, "x", obs, nil, nil); err != nil || calls != asyncRuns-1 {
		t.Fatalf("same: %v after %d runs", err, calls)
	}
	flaky := func(string, []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		return FlowObs{"f": {{{1}}, {{3}}}}, nil, nil, nil
	}
	if err := checkRepeat(flaky, "x", obs, nil, nil); err == nil || !strings.Contains(err.Error(), "determinism") {
		t.Errorf("a differing run passed: %v", err)
	}
	strs := func(string, []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		return obs, FlowStrObs{"f": {{{"a"}}}}, nil, nil
	}
	if err := checkRepeat(strs, "x", obs, nil, nil); err == nil {
		t.Error("a differing string sequence passed")
	}
	bad := func(string, []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		return nil, nil, nil, fmt.Errorf("boom")
	}
	if err := checkRepeat(bad, "x", obs, nil, nil); err == nil {
		t.Error("a failing run passed")
	}
}

// G18: only the callee of a then-callback or stream-event hop is declared as called by the SDK; no other hop is.
func TestSDKCallbacks(t *testing.T) {
	vs := []ComboVariant{
		{Hops: []Hop{{Edge: "then-callback", Callee: "fixture.dart:5:1 cb"}, {Edge: "arg-param", Callee: "fixture.dart:9:1 other"}}},
		{Hops: []Hop{{Edge: "stream-event"}, {Edge: "stream-event", Callee: "fixture.dart:7:1 ls"}}},
	}
	got := sdkCallbacks(vs)
	if len(got) != 2 || !got["fixture.dart:5:1 cb"] || !got["fixture.dart:7:1 ls"] {
		t.Errorf("sdkCallbacks = %v", got)
	}
}

// G18: only the callee of an arg-param or chan-recv hop is declared as started by a `go` statement; no other hop is.
func TestGoStarts(t *testing.T) {
	vs := []ComboVariant{
		{Hops: []Hop{{Edge: "arg-param", Callee: "fixture.go:5:6 ctxGoE"}, {Edge: "return-result", Callee: "fixture.go:9:6 other"}}},
		{Hops: []Hop{{Edge: "chan-send"}, {Edge: "chan-recv", Callee: "fixture.go:7:6 ctxChanE"}}},
	}
	got := goStarts(vs)
	if len(got) != 2 || !got["fixture.go:5:6 ctxGoE"] || !got["fixture.go:7:6 ctxChanE"] {
		t.Errorf("goStarts = %v", got)
	}
}

// G18: only the closure that a `capture` hop names is declared as run by a thread; no other hop is.
func TestRustStarts(t *testing.T) {
	vs := []ComboVariant{
		{Hops: []Hop{{Edge: "capture", Callee: "fixture.rs:5:36 closure"}, {Edge: "arg-param", Callee: "fixture.rs:9:8 ctx_thread_e"}}},
		{Hops: []Hop{{Edge: "capture", Callee: "fixture.rs:7:25 closure"}, {Edge: "capture", Callee: "fixture.rs:8:29 closure"}, {Edge: "chan-recv"}}},
	}
	got := rustStarts(vs)
	if len(got) != 3 || !got["fixture.rs:5:36 closure"] || !got["fixture.rs:7:25 closure"] || !got["fixture.rs:8:29 closure"] {
		t.Errorf("rustStarts = %v", got)
	}
}

// The listener of a default StreamController runs from a microtask: its stack has no fixture frame (File "", line 0), so the site is the
// `add` that the stream-add hop names, and the std-callback resolves there with the via_entry StreamController.add.
func TestListenerSite(t *testing.T) {
	const listener = "fixture.dart:8:68 func-lit"
	v := ComboVariant{Func: "f", Hops: []Hop{
		{Edge: "stream-add", Site: "fixture.dart:12:7"},
		{Edge: "stream-event", Site: "fixture.dart:8:56", Callee: listener},
	}}
	e, ok := listenerSite(rt.Call{Callee: listener}, v, "fixture.dart")
	if !ok || e != (Edge{Line: 12, Col: 7, Callee: listener, Via: "std"}) {
		t.Fatalf("got %+v, %v", e, ok)
	}
	other := ComboVariant{Func: "f", Hops: []Hop{{Edge: "stream-add", Site: "lib/a.dart:12:7"}, v.Hops[1]}}
	if e, ok := listenerSite(rt.Call{Callee: listener}, other, "fixture.dart"); !ok || e.File != "lib/a.dart" || e.Line != 12 {
		t.Errorf("an add in another file: got %+v, %v", e, ok)
	}
	for name, c := range map[string]rt.Call{
		"a call with a site":    {File: "fixture.dart", Line: 3, Col: 1, Callee: listener},
		"another callee":        {Callee: "fixture.dart:3:14 body"},
		"a package init call":   {Callee: listener, Init: true},
		"a call of the nothing": {},
	} {
		if e, ok := listenerSite(c, v, "fixture.dart"); ok {
			t.Errorf("%s: rewritten to %+v", name, e)
		}
	}
	if e, ok := listenerSite(rt.Call{Callee: listener}, ComboVariant{Hops: v.Hops[1:]}, "fixture.dart"); ok {
		t.Errorf("a variant with no stream-add hop: rewritten to %+v", e)
	}
	// the runtime is told to let std run these callees, and no other
	if got := loopListeners([]ComboVariant{v, {Func: "g"}}, "fixture.dart"); !slices.Equal(got, []string{listener}) {
		t.Errorf("loopListeners = %v", got)
	}
	b, err := os.ReadFile("testdata/listen/fixture.dart")
	if err != nil {
		t.Fatal(err)
	}
	got, err := ResolveDartFiles(map[string][]byte{"fixture.dart": b}, "fixture.dart", []string{"std-callback"}, []Edge{e})
	if err != nil {
		t.Fatal(err)
	}
	if r := got[0]; !r.Implicit || r.Kind != "std-callback" || r.ViaEntry != "StreamController.add" || r.Line != 12 || r.Col != 7 {
		t.Errorf("got %+v", r)
	}
}

// G22: check-grammar -set combos-dyn passes with no tree; the tree's rows have a dyn ctx, and `dir` (ret or absent) tells the combo id; the list
// of its contexts is the one of harness/combos.
func TestCheckComboDynFiles(t *testing.T) {
	root := t.TempDir()
	if errs := CheckComboDynFiles(root, "go"); len(errs) != 0 {
		t.Fatalf("no tree: %v", errs)
	}
	dir := filepath.Join(root, "combos", "go", "dyn", "truth")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	row := func(ctx, combo, extra string) string {
		return `{"combo":"` + combo + `","ctx":"` + ctx + `",` + extra + `"fixture":"f","flow":true,"func":"a","hops":[],"id":"x--` + ctx + `","implicit":false,"sink":"fixture.go:5:1","source":"fixture.go:3:1","type":"int"}` + "\n"
	}
	check := func(lines ...string) []string {
		if err := os.WriteFile(filepath.Join(dir, "f.flow.jsonl"), []byte(strings.Join(lines, "")), 0o644); err != nil {
			t.Fatal(err)
		}
		return CheckComboDynFiles(root, "go")
	}
	if errs := check(row("reflect-call", "go-f@reflect-call", ""), row("reflect-index", "go-f@reflect-index:ret", `"dir":"ret",`)); len(errs) != 0 {
		t.Errorf("both directions: %v", errs)
	}
	if errs := check(row("go", "go-f@go", "")); len(errs) != 1 || !strings.Contains(errs[0], "not one of its contexts") {
		t.Errorf("an async row in the dyn tree: %v", errs)
	}
	n := 0
	for _, l := range []string{"go", "dart", "rust"} {
		for _, c := range combos.DynContexts(l) {
			n++
			if !treeCtxs[setDyn][c] {
				t.Errorf("%s is not in the dyn contexts here", c)
			}
		}
	}
	if n != len(treeCtxs[setDyn]) {
		t.Errorf("%d dyn contexts in harness/combos, %d here", n, len(treeCtxs[setDyn]))
	}
}

// G22: the callees that a dyn context declares as run by reflect.Value.Call are those of its arg-param hops, and no other.
func TestGoReflectCallees(t *testing.T) {
	vs := []ComboVariant{{Hops: []Hop{{Edge: "arg-param", Site: "f.go:3:1", Callee: "f.go:9:6"}, {Edge: "return-result", Callee: "f.go:9:6"}, {Edge: "capture", Callee: "f.go:4:1"}}}}
	got := goReflectCallees(vs)
	if len(got) != 1 || !got["f.go:9:6"] {
		t.Errorf("callees = %v", got)
	}
}

// G22: the callees that a dyn context declares as run by Function.apply are those of the arg-param hops of the fn-apply variants, and no other.
func TestDartApplyCallees(t *testing.T) {
	vs := []ComboVariant{
		{Ctx: "fn-apply", Hops: []Hop{{Edge: "arg-param", Callee: "fixture.dart:5:14 ctxApplyE"}}},
		{Ctx: "dynamic-fn", Hops: []Hop{{Edge: "arg-param", Callee: "fixture.dart:9:14 ctxDynFnE"}}},
		{Ctx: "fn-apply", Hops: []Hop{{Edge: "return-result", Callee: "fixture.dart:12:14 other"}}},
	}
	got := dartApplyCallees(vs)
	if len(got) != 1 || !got["fixture.dart:5:14 ctxApplyE"] {
		t.Errorf("got %v", got)
	}
}

// G23: the rows of the nest tree have a ctx <outer>+<inner>, and the list here is the one of harness/combos.
func TestCheckComboNestFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "combos", "go", "nest", "truth")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	row := func(ctx, combo, extra string) string {
		return `{"combo":"` + combo + `","ctx":"` + ctx + `",` + extra + `"fixture":"f","flow":true,"func":"a","hops":[],"id":"x--` + ctx + `","implicit":false,"sink":"fixture.go:5:1","source":"fixture.go:3:1","type":"int"}` + "\n"
	}
	check := func(lines ...string) []string {
		if err := os.WriteFile(filepath.Join(dir, "f.flow.jsonl"), []byte(strings.Join(lines, "")), 0o644); err != nil {
			t.Fatal(err)
		}
		return CheckComboNestFiles(root, "go")
	}
	if errs := check(row("call+closure", "go-f@call+closure", ""), row("iface+field", "go-f@iface+field:ret", `"dir":"ret",`)); len(errs) != 0 {
		t.Errorf("both directions: %v", errs)
	}
	for _, ctx := range []string{"call", "call+call", "async+call", "go+closure"} {
		if errs := check(row(ctx, "go-f@"+ctx, "")); len(errs) != 1 || !strings.Contains(errs[0], "not one of its contexts") {
			t.Errorf("%s in the nest tree: %v", ctx, errs)
		}
	}
	pairs := combos.NestPairs()
	for _, c := range pairs {
		if !nestCtxs[c] {
			t.Errorf("%s is not in nestCtxs", c)
		}
	}
	if len(pairs) != 23 || len(nestCtxs) != len(pairs) {
		t.Errorf("%d nest pairs in harness/combos, %d here", len(pairs), len(nestCtxs))
	}
}

// TRY-a: the try tree's rows have one of its contexts, in the argument direction; the list equals that of harness/combos (every language's).
func TestCheckComboTryFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "combos", "go", "try", "truth")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if errs := CheckComboTryFiles(t.TempDir(), "go"); errs != nil {
		t.Errorf("a language with no try tree: %v", errs)
	}
	seen := map[string]bool{}
	for _, lang := range []string{"go", "dart", "rust"} {
		for _, c := range combos.TryContexts(lang) {
			seen[c] = true
			if !tryCtxs[c] {
				t.Errorf("%s is not in tryCtxs", c)
			}
		}
	}
	if len(seen) != len(tryCtxs) {
		t.Errorf("%d try contexts in harness/combos, %d here", len(seen), len(tryCtxs))
	}
	row := func(ctx string) string {
		return `{"combo":"go-f@` + ctx + `","ctx":"` + ctx + `","fixture":"f","flow":true,"hops":[],"id":"x","type":"int"}` + "\n"
	}
	for ctx, bad := range map[string]bool{"try-swallow": false, "try-rethrow": false, "call": true, "go": true, "reflect-call": true} {
		if err := os.WriteFile(filepath.Join(dir, "f.flow.jsonl"), []byte(row(ctx)), 0o644); err != nil {
			t.Fatal(err)
		}
		errs := CheckComboTryFiles(root, "go")
		if got := len(errs) > 0 && strings.Contains(strings.Join(errs, "\n"), "not one of its contexts"); got != bad {
			t.Errorf("ctx %s: %v", ctx, errs)
		}
	}
}

// G23: the return hops of a nest context are the inner context's, then the outer's.
func TestRetHopsOfNest(t *testing.T) {
	got, ok := retHopsOf("iface+closure")
	if want := "capture,closure-call,return-result,arg-param,dispatch,return-result"; !ok || strings.Join(got, ",") != want {
		t.Errorf("iface+closure: %v %v, want %s", got, ok, want)
	}
	if _, ok := retHopsOf("call+go2"); ok {
		t.Error("an unknown inner context has hops")
	}
	if got, ok := retHopsOf("call"); !ok || strings.Join(got, ",") != "arg-param,return-result" {
		t.Errorf("call: %v %v", got, ok)
	}
	if a, _ := retHopsOf("call+closure"); len(retHops["call"]) != 2 || len(a) != 5 {
		t.Errorf("retHops was changed by a lookup: %v", a)
	}
}

// G23: the static dispatch contexts of Rust have the call, the dispatch the compiler resolves (or, for the control, the dynamic one), then the result.
func TestRetHopsOfStaticDispatch(t *testing.T) {
	for ctx, want := range map[string]string{"bound": "static-dispatch", "impl-arg": "static-dispatch", "impl-ret": "static-dispatch", "bound-dyn": "dispatch"} {
		got, ok := retHopsOf(ctx)
		if w := "arg-param," + want + ",return-result"; !ok || strings.Join(got, ",") != w {
			t.Errorf("%s: %v %v, want %s", ctx, got, ok, w)
		}
	}
}

// G23: the Dart mixin context calls the method of the mixin on an instance of a class that applies it, then takes the result.
func TestRetHopsOfMixin(t *testing.T) {
	got, ok := retHopsOf("mixin")
	if w := "arg-param,return-result"; !ok || strings.Join(got, ",") != w {
		t.Errorf("mixin: %v %v, want %s", got, ok, w)
	}
}

// A control row whose sink is constant over the four sources but takes more than one value over the probe sources is marked
// value_dependent; the flow rows and the controls that do not vary have no mark (docs/SPEC.md §8).
func TestTakeCombosValueDependentControl(t *testing.T) {
	root := comboRoot(t, nil)
	p := filepath.Join(root, "combos", "go", "fixtures", "ifstmt", "fixture.go")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(b), "\t\tx = 10\n\t}\n\tsink(x)", "\t\tx = 10\n\t}; if src > 100000 && src%2 == 1 { x = 11 }\n\tsink(x)", 1) // on the line of the `}`: the lines of the fixture stay
	// a flow variant that does not survive a probe source: the probe pass runs the controls only, so the take is not affected
	edited = strings.Replace(edited, "func ctxCall(src int) {rt.P(\"fixture.go:9:6 ctxCall\")\n\tx := 20", "func ctxCall(src int) {rt.P(\"fixture.go:9:6 ctxCall\")\n\tx := 20; if src > 100000 { panic(\"probe\") }", 1)
	if edited == string(b) {
		t.Fatal("the control of the fixture is not where the test edits it")
	}
	if err := os.WriteFile(p, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := takeCombos(t, root)
	if err != nil {
		t.Fatal(err)
	}
	var marked, flows int
	for _, l := range strings.Split(strings.TrimSpace(string(files["ifstmt.flow.jsonl"])), "\n") {
		if strings.Contains(l, `"flow":true`) && strings.Contains(l, "value_dependent") {
			t.Errorf("a flow row has the mark: %s", l)
		}
		if strings.Contains(l, `"flow":true`) {
			flows++
		}
		if strings.Contains(l, `"id":"ctrl-1--call"`) && strings.Contains(l, `"value_dependent":true`) {
			marked++
		}
	}
	if marked != 1 || flows == 0 {
		t.Errorf("marked controls %d (want 1), flow rows %d", marked, flows)
	}
}

// G22: in the dyn set the declared kinds replace the row's own; in the async set they are added once.
func TestDeclaredKinds(t *testing.T) {
	row := []string{"tostring", "std-callback"}
	if got := declaredKinds(setDyn, row, []string{"std-callback"}); !slices.Equal(got, []string{"std-callback"}) {
		t.Errorf("dyn: %v, want the declared kinds alone", got)
	}
	if got := declaredKinds(setAsync, row, []string{"await-std", "std-callback"}); !slices.Equal(got, []string{"tostring", "std-callback", "await-std"}) {
		t.Errorf("async: %v", got)
	}
	if !slices.Equal(row, []string{"tostring", "std-callback"}) {
		t.Errorf("the row's kinds were changed: %v", row)
	}
}

// checkRepeat names the variant that differs, and sees a call that appears or vanishes between runs, but not a reordered one.
func TestCheckRepeatCalls(t *testing.T) {
	obs := FlowObs{"f": {{{1}}}, "g": {{{2}}}}
	a, b := rt.Call{Callee: "a"}, rt.Call{Callee: "b"}
	run := func(lg map[string][]rt.Call) func(string, []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) {
		return func(string, []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error) { return obs, nil, lg, nil }
	}
	first := map[string][]rt.Call{"f": {a, b}, "g": {a}}
	if err := checkRepeat(run(map[string][]rt.Call{"f": {b, a}, "g": {a}}), "x", obs, nil, first); err != nil {
		t.Errorf("a reordered call log failed: %v", err)
	}
	err := checkRepeat(run(map[string][]rt.Call{"f": {a, b}, "g": {a, b}}), "x", obs, nil, first)
	if err == nil || !strings.Contains(err.Error(), "determinism: g:") {
		t.Errorf("an extra call in g: %v", err)
	}
}
