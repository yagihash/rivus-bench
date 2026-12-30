package axes

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/truth"
)

func TestEnds(t *testing.T) {
	src := []byte("package main\n\nfunc flow_int() {\n\ta := source()\n\tsink(a)\n}\n\nfunc twice() {\n\tsink(source())\n\tsink(1)\n}\n")
	from, to, err := goEnds(src, "flow_int")
	if err != nil || from != "fixture.go:4:7" || to != "fixture.go:5:2" {
		t.Errorf("flow_int: %q %q %v", from, to, err)
	}
	if _, _, err := goEnds(src, "twice"); err == nil || !strings.Contains(err.Error(), "2 sink calls") {
		t.Errorf("two sinks: %v", err)
	}
	if _, _, err := goEnds(src, "nope"); err == nil {
		t.Error("a function that is not there")
	}
}

// obsOf makes the observation of a function that got the values (one per source value) in one run.
func obsOf(fn string, per ...[]int) truth.FlowObs {
	var o [][][]int
	for _, v := range per {
		o = append(o, [][]int{v})
	}
	return truth.FlowObs{fn: o}
}

func TestCheckRun(t *testing.T) {
	changing := obsOf("f", []int{-1}, []int{6}, []int{-37}, []int{1000})
	constant := obsOf("f", []int{20}, []int{20}, []int{20}, []int{20})
	silent := obsOf("f", nil, nil, nil, nil)
	for _, c := range []struct {
		name string
		flow bool
		obs  truth.FlowObs
		want string
	}{
		{"a flow that follows the source", true, changing, ""},
		{"a control that does not", false, constant, ""},
		{"a flow that does not change", true, constant, "is a flow but"},
		{"a control that changes", false, changing, "is a control but the sink's value changes"},
		{"a control that never reaches its sink", false, silent, "never called"},
	} {
		got := checkRun("f", c.flow, "int", c.obs, nil)
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: %q", c.name, got)
		}
	}
	strs := truth.FlowStrObs{"f": {{{"src-1"}}, {{"src6"}}, {{"src-37"}}, {{"src1000"}}}}
	if got := checkRun("f", true, "string", truth.FlowObs{"f": make([][][]int, 4)}, strs); got != "" {
		t.Errorf("a string flow: %q", got)
	}
}

// flowFile is the flow file of a fixture of the table of the tests, with the control of the string pair at the given positions.
func flowFile(fixture string, ctrlStringSource, ctrlStringSink string) string {
	row := func(typ string, flow bool, src, sink string) string {
		role := RoleCtrl
		if flow {
			role = RoleFlow
		}
		fn := FuncName(role, typ)
		b, _ := truth.Canon(Row{Fixture: fixture, Flow: flow, Func: fn, ID: RowID(typ, role), Sink: sink, Source: src, Type: typ, Axis: "ctx", Variant: "local", Pair: PairID(fixture, typ)})
		return string(b)
	}
	return row("int", true, "fixture.go:10:7", "fixture.go:12:2") + row("int", false, "fixture.go:16:7", "fixture.go:18:2") +
		row("string", true, "fixture.go:22:7", "fixture.go:24:2") + row("string", false, ctrlStringSource, ctrlStringSink)
}

// The check of the committed truth names a control that has the (source, sink) of a flow row of its file, and passes without one.
func TestCheckTruthPositionPair(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "go", "ctx", ctxTable)
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	write := func(flow string) {
		t.Helper()
		if err := WriteTruth(root, "go", map[string][]byte{"ctx--local.flow.jsonl": []byte(flow), "ctx--local.calls.jsonl": nil}); err != nil {
			t.Fatal(err)
		}
	}
	write(flowFile("ctx--local", "fixture.go:28:7", "fixture.go:30:2"))
	if errs := CheckTruth(root, "go"); len(errs) != 0 {
		t.Fatalf("a clean file: %v", errs)
	}
	write(flowFile("ctx--local", "fixture.go:22:7", "fixture.go:24:2"))
	errs = CheckTruth(root, "go")
	if len(errs) != 1 || !strings.Contains(errs[0], "string--ctrl") {
		t.Fatalf("a control with the pair of a flow row: %v", errs)
	}
	write("")
	if errs := CheckTruth(root, "go"); len(errs) == 0 {
		t.Error("an empty flow file passes")
	}
}

// Writing the truth twice settles in the same state, removes the files of a fixture that is gone, and makes no tree.
func TestWriteTruth(t *testing.T) {
	root := t.TempDir()
	if err := WriteTruth(root, "go", map[string][]byte{"a.flow.jsonl": []byte("x")}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "axes")); err == nil {
		t.Fatal("the tree was made")
	}
	if err := os.MkdirAll(Dir(root, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, files := range []map[string][]byte{{"a.flow.jsonl": []byte("x")}, {"a.flow.jsonl": []byte("x")}, {"b.calls.jsonl": nil}} {
		if err := WriteTruth(root, "go", files); err != nil {
			t.Fatal(err)
		}
	}
	ents, _ := os.ReadDir(TruthDir(root, "go"))
	if len(ents) != 1 || ents[0].Name() != "b.calls.jsonl" {
		t.Errorf("the files: %v", ents)
	}
}

func TestMeta(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "truth", "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "truth", "go", "_meta.json"), []byte(`{"toolchain":"go1.27.5","contexts":["x"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := Meta(root, "go")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m["toolchain"] != "go1.27.5" || m["contexts"] != nil || len(m["axes"].(map[string]any)) != len(PlanFor("go")) {
		t.Errorf("%s", b)
	}
	if m["pub_cache"] != nil {
		t.Errorf("go has no pub cache: %s", b)
	}
}

// Every committed Dart fixture that imports the hosted dependency belongs to an axis that _meta.json's pub_cache names, and the directory
// it names holds the dependency.
func TestMetaPubCache(t *testing.T) {
	root := filepath.Join("..", "..")
	b, err := Meta(root, "dart")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		PubCache struct {
			Dir  string   `json:"dir"`
			Axes []string `json:"axes"`
		} `json:"pub_cache"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(root, m.PubCache.Dir, "hosted", "example.invalid", "rb_hostdep-1.0.0", "lib", "rb_hostdep.dart")
	if _, err := os.Stat(lib); err != nil {
		t.Error(err)
	}
	files, err := filepath.Glob(filepath.Join(root, "axes", "dart", "fixtures", "*", "*.dart"))
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		axis, _, _ := strings.Cut(filepath.Base(filepath.Dir(f)), "--")
		if strings.Contains(string(src), "'package:rb_hostdep/") && !slices.Contains(m.PubCache.Axes, axis) {
			t.Errorf("%s needs the pub cache, and pub_cache.axes does not name %s", f, axis)
		}
	}
}

// takeCalls of a variant that lists no implicit-call kind fails on any implicit call. One that lists a kind hands the call, with its via, to
// the resolver, which is what decides whether a listed kind claims it.
func TestTakeCallsImplicit(t *testing.T) {
	var got []truth.Edge
	claim := true
	l := truth.Lang{File: "fixture.dart", Resolve: func(_ []byte, kinds []string, edges []truth.Edge) ([]truth.Resolved, error) {
		got = edges
		if !claim {
			return nil, errors.New("no listed kind claims the call")
		}
		var out []truth.Resolved
		for _, e := range edges {
			out = append(out, truth.Resolved{Edge: e, Implicit: e.Via != "", Kind: map[bool]string{true: "std-callback"}[e.Via != ""]})
		}
		return out, nil
	}}
	log := map[string][]rt.Call{"flow_int": {{File: "fixture.dart", Line: 5, Col: 3, Callee: "fixture.dart:9:6 f", Via: "std"}, {File: "fixture.dart", Line: 6, Col: 3, Callee: "fixture.dart:12:6 g"}}}
	if _, err := takeCalls(l, "x", nil, nil, nil, log); err == nil || !strings.Contains(err.Error(), "not an explicit call") {
		t.Errorf("no kinds, an implicit call: %v", err)
	}
	b, err := takeCalls(l, "x", []string{"std-callback"}, nil, nil, log)
	if err != nil || len(got) != 2 || got[0].Via != "std" || !strings.Contains(string(b), `"kind":"std-callback"`) {
		t.Errorf("a listed kind: %v %v %s", err, got, b)
	}
	claim = false
	if _, err := takeCalls(l, "x", []string{"std-callback"}, nil, nil, log); err == nil || !strings.Contains(err.Error(), "no listed kind claims") {
		t.Errorf("a call that no listed kind claims: %v", err)
	}
	claim = true
	// A deferred call's line has the position of its defer statement in stmt; the other kinds have none.
	d := truth.Lang{File: "fixture.go", Resolve: func(_ []byte, _ []string, edges []truth.Edge) ([]truth.Resolved, error) {
		return []truth.Resolved{{Edge: edges[0], Implicit: true, Kind: "defer", StmtCol: 2}}, nil
	}}
	deferredLog := map[string][]rt.Call{"flow_int": {{File: "fixture.go", Line: 9, Col: 1, Callee: "fixture.go:6:8 func", Stmt: 6}}}
	b, err = takeCalls(d, "x", []string{"defer"}, nil, nil, deferredLog)
	if err != nil || !strings.Contains(string(b), `"kind":"defer","site":"fixture.go:9:1","stmt":"fixture.go:6:2"`) {
		t.Errorf("a deferred call: %v %s", err, b)
	}
	if b, err = takeCalls(l, "x", []string{"std-callback"}, nil, nil, map[string][]rt.Call{"flow_int": {{File: "fixture.dart", Line: 5, Col: 3, Callee: "fixture.dart:9:6 f", Via: "std", Stmt: 4}}}); err != nil || strings.Contains(string(b), `"stmt"`) {
		t.Errorf("another kind has no stmt: %v %s", err, b)
	}
	// An explicit call needs no kind.
	log = map[string][]rt.Call{"flow_int": {{File: "fixture.dart", Line: 6, Col: 3, Callee: "fixture.dart:12:6 g"}}}
	claim = true
	if _, err := takeCalls(l, "x", nil, nil, nil, log); err != nil {
		t.Errorf("an explicit call: %v", err)
	}
}
