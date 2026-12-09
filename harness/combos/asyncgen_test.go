package combos

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// G18: the Dart async set has one fixture per fixture of the pkg set (a pkg n/a cell, or a todo fixture, has none), with a variant for
// each context and representative that is not an n/a or todo cell.
func TestGenerateAsyncDart(t *testing.T) {
	root, abs := xmodRoot(t, "dart")
	if err := GenerateAsync(root, "dart"); err != nil {
		t.Fatal(err)
	}
	if err := GenerateAsync(root, "swift"); err == nil {
		t.Error("there is no async generator for swift, but GenerateAsync(swift) did not fail")
	}
	na, err := dartNA(abs)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "combos", "dart", "async", "fixtures")
	ents, err := os.ReadDir(base)
	if err != nil || len(ents) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	for _, e := range ents {
		if na[e.Name()+"@pkg"] != "" {
			t.Errorf("%s has a pkg n/a cell, so it has no async fixture", e.Name())
		}
	}
	src, err := os.ReadFile(filepath.Join(base, "adjacentstrings", "fixture.dart"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"__await()", "__then()", "__listen()", "__awaitfor()"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("fixture.dart has no %s", want)
		}
	}
}

// G18: the Go async set has one fixture per fixture of the base set whose pkg cell is not n/a, with a variant per context (go, chan, wg),
// each calling the sink once (after the goroutine's completion), and the receive of chan is written before the send in the text but
// is the second hop.
func TestGenerateAsyncGo(t *testing.T) {
	root, _ := xmodRoot(t, "go")
	if err := GenerateAsync(root, "go"); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "combos", "go", "async", "fixtures")
	if _, err := os.Stat(filepath.Join(base, "valuespec--package-call")); err == nil {
		t.Error("valuespec--package-call has a pkg n/a cell, so it has no async fixture")
	}
	src, err := os.ReadFile(filepath.Join(base, "ifstmt--if", "fixture.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"__go()", "__chan()", "__wg()", "<-ctxDone", "ctxGroup.Wait()", "ctxCh <- ctxS"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("fixture.go has no %s", want)
		}
	}
	rec, err := os.ReadFile(filepath.Join(base, "ifstmt--if", "combo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Variants []comboVariant `json:"variants"`
	}
	if err := json.Unmarshal(rec, &c); err != nil {
		t.Fatal(err)
	}
	for _, v := range c.Variants {
		if v.Ctx != "chan" {
			continue
		}
		if len(v.Hops) != 2 || v.Hops[0].Edge != "chan-send" || v.Hops[1].Edge != "chan-recv" || v.Hops[1].Callee == "" {
			t.Errorf("%s hops = %+v", v.Func, v.Hops)
		}
	}
}

// G18: the Go return direction is generated into <fixture>--ret next to <fixture>, with the sink in the caller and the result sent
// back by a channel or a shared variable; the argument fixtures are not touched.
func TestGenerateAsyncGoRet(t *testing.T) {
	root, _ := xmodRoot(t, "go")
	if err := GenerateAsync(root, "go"); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "combos", "go", "async", "fixtures")
	for _, d := range []string{"ifstmt--if", "ifstmt--if--ret"} {
		if _, err := os.Stat(filepath.Join(base, d, "fixture.go")); err != nil {
			t.Errorf("%s has no fixture: %v", d, err)
		}
	}
	if _, err := os.Stat(filepath.Join(base, "valuespec--package-call--ret")); err == nil {
		t.Error("valuespec--package-call has a pkg n/a cell, so it has no return fixture either")
	}
	src, err := os.ReadFile(filepath.Join(base, "ifstmt--if--ret", "fixture.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ctxRes <- x", "ctxR := <-ctxRes", "ctxCh <- x", "*ctxOut = x", "ctxR := ctxVal"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("the return fixture has no %q", want)
		}
	}
}

// G18: the Rust async set has one crate per fixture of the base set whose pkg cell is not n/a (or todo), with a variant per context
// (thread, mpsc, scope); each context names the closure that std runs by a `capture` hop (the take declares its spawn from it), and
// mpsc joins the sender before the reader calls the callee, so a body that panics leaves no thread behind.
func TestGenerateAsyncRust(t *testing.T) {
	root, _ := xmodRoot(t, "rust")
	if err := GenerateAsync(root, "rust"); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "combos", "rust", "async", "fixtures")
	src, err := os.ReadFile(filepath.Join(base, "assert", "fixture.rs"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"_thread()", "_mpsc()", "_scope()", "std::thread::scope(|s| {", "s.spawn(|| {", "ctx_rx.recv()"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("fixture.rs has no %s", want)
		}
	}
	rec, err := os.ReadFile(filepath.Join(base, "assert", "combo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Variants []comboVariant `json:"variants"`
	}
	if err := json.Unmarshal(rec, &c); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"thread": "capture arg-param", "mpsc": "capture chan-send chan-recv arg-param", "scope": "capture capture arg-param"}
	for _, v := range c.Variants {
		var edges []string
		for _, h := range v.Hops {
			edges = append(edges, h.Edge)
		}
		if got := strings.Join(edges, " "); got != want[v.Ctx] {
			t.Errorf("%s hops = %s, want %s", v.Func, got, want[v.Ctx])
		}
	}
}

// G18: the Rust return direction is generated into <fixture>--ret next to <fixture>, with the sink in the caller and the hops in the order
// of the return direction; a fixture of ret/na.json (form X) has no return crate, and the argument crates are not touched.
func TestGenerateAsyncRustRet(t *testing.T) {
	root, _ := xmodRoot(t, "rust")
	if err := GenerateAsync(root, "rust"); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "combos", "rust", "async", "fixtures")
	if _, err := os.Stat(filepath.Join(base, "assert--ret")); err == nil {
		t.Error("assert is in ret/na.json, so it has no return crate")
	}
	dir := filepath.Join(base, "expressions-array-expr-arrayexpression--list--ret")
	src, err := os.ReadFile(filepath.Join(dir, "fixture.rs"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ctx_h.join()", "ctx_tx.send(ctx_v)", "ctx_rx.recv()", "s.spawn(|| -> i64 {"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("the return crate has no %q", want)
		}
	}
	rec, err := os.ReadFile(filepath.Join(dir, "combo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Variants []comboVariant `json:"variants"`
	}
	if err := json.Unmarshal(rec, &c); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"thread": "capture arg-param return-result", "mpsc": "capture arg-param chan-send chan-recv", "scope": "capture capture arg-param return-result"}
	for _, v := range c.Variants {
		var edges []string
		for _, h := range v.Hops {
			edges = append(edges, h.Edge)
		}
		if got := strings.Join(edges, " "); got != want[v.Ctx] {
			t.Errorf("%s hops = %s, want %s", v.Func, got, want[v.Ctx])
		}
	}
}
