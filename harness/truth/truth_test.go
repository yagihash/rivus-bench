package truth

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
)

const src = `package main

import "fmt"

type T struct{}

func (T) String() string {
	return "t"
}

func f() {
	g()
	fmt.Println(T{})
	for range it {
	}
	g(); g()
}
`

func TestCanon(t *testing.T) {
	type s struct {
		Z int            `json:"z"`
		A string         `json:"a"`
		M map[string]any `json:"m"`
	}
	b, err := Canon(s{1, "<&>", map[string]any{"y": []int{1}, "b": nil}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"a":"<&>","m":{"b":null,"y":[1]},"z":1}` + "\n"; string(b) != want {
		t.Errorf("got %q want %q", b, want)
	}
}

func TestResolveExplicitColumn(t *testing.T) {
	got, err := Resolve([]byte(src), nil, []Edge{{Line: 12, Callee: "x g"}})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Col != 2 || got[0].Implicit {
		t.Errorf("got %+v", got[0])
	}
}

// A call whose callee is a function literal is reported at the line of its opening
// parenthesis, which is the line of the closing brace; the site is where the call starts (line 4, column 7).
func TestResolveFuncLitCall(t *testing.T) {
	const lit = "package main\n\nfunc f() {\n\tx := func(n int) int {\n\t\treturn n\n\t}(1)\n}\n"
	got, err := Resolve([]byte(lit), nil, []Edge{{Line: 6, Callee: "x func-lit"}})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Line != 4 || got[0].Col != 7 || got[0].Implicit {
		t.Errorf("got %+v", got[0])
	}
}

func TestResolveImplicit(t *testing.T) {
	edge := Edge{Line: 13, Callee: "x T.String", Via: "std"}
	got, err := Resolve([]byte(src), []string{"tostring"}, []Edge{edge})
	if err != nil {
		t.Fatal(err)
	}
	if r := got[0]; r.Col != 2 || !r.Implicit || r.Kind != "tostring" || r.ViaEntry != "fmt.Println" {
		t.Errorf("got %+v", r)
	}
	// the construct must be on the line: the range statement of line 14
	got, err = Resolve([]byte(src), []string{"range-func"}, []Edge{{Line: 14, Callee: "x y"}})
	if err != nil || got[0].Col != 2 || got[0].Kind != "range-func" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestResolveFailures(t *testing.T) {
	for name, c := range map[string]struct {
		kinds []string
		edges []Edge
		want  string
	}{
		"observed implicit call not listed":       {nil, []Edge{{Line: 13, Callee: "x T.String", Via: "std"}}, "no construct"},
		"observed call without a call expression": {nil, []Edge{{Line: 14, Callee: "x y"}}, "no construct"},
		"listed implicit call not observed":       {[]string{"tostring"}, []Edge{{Line: 12, Callee: "x g"}}, "listed but not observed"},
		"unknown kind":                            {[]string{"nope"}, nil, "unknown kind"},
		"several candidates":                      {nil, []Edge{{Line: 16, Callee: "x g"}}, "2 candidate"},
	} {
		_, err := Resolve([]byte(src), c.kinds, c.edges)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}

func TestWalk(t *testing.T) {
	// two decisions: the second is asked only when the first is false
	run := func(p []bool) (rt.Run, error) {
		n := 1
		if len(p) == 0 || !p[0] {
			n = 2
		}
		a := make([]bool, n)
		copy(a, p)
		return rt.Run{Answered: a}, nil
	}
	runs, err := Walk(run)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range runs {
		got = append(got, rt.FormatSeq(r.Answered))
	}
	if g := strings.Join(got, ";"); g != "0,0;1;0,1" {
		t.Errorf("got %s", g)
	}
}

// probedSrc: f calls g twice (a loop would do the same); g holds a function literal.
const probedSrc = `package main

func f() {rt.P("fixture.go:3:6 f")
	rt.T(1)
	g()
	rt.T(2)
	g()
}

func g() {rt.P("fixture.go:10:6 g")
	rt.T(10)
	h := func() {rt.P("fixture.go:12:7 func-lit")
		rt.T(11)
	}
	h()
}
`

func TestFixtureLines(t *testing.T) {
	calls := []rt.Call{{Callee: "fixture.go:3:6 f"}, {File: "fixture.go", Line: 5, Callee: "fixture.go:10:6 g"}, {File: "fixture.go", Line: 7, Callee: "fixture.go:10:6 g"}, {File: "fixture.go", Line: 15, Callee: "fixture.go:12:7 func-lit"}}
	run := func(d bool) rt.Run {
		return rt.Run{Marks: []int{1, 10, 11, 2, 10, 11}, Lines: []int{4, 11, 13, 6, 11, 13}, End: "return", Answered: []bool{d}, Calls: calls, Acts: []rt.Act{
			{Callee: "fixture.go:3:6 f", End: "return"},
			{Callee: "fixture.go:10:6 g", Entry: 1, End: "return"}, {Callee: "fixture.go:12:7 func-lit", Entry: 2, End: "return"},
			{Callee: "fixture.go:10:6 g", Entry: 4, End: "return"}, {Callee: "fixture.go:12:7 func-lit", Entry: 5, End: "return"}}}
	}
	cfg, _, err := Fixture(GoLang, "k--v", probedSrc, table.Row{}, [][]rt.Run{{run(false), run(true)}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"fixture":"k--v","func":"fixture.go:3:6 f","runs":[{"d":[[false],[true]],"end":"return","marks":[1,10,11,2,10,11]}],"scope":"run"}
{"fixture":"k--v","func":"fixture.go:10:6 g","runs":[{"d":[[false],[true]],"end":"return","marks":[10]}],"scope":"func"}
{"fixture":"k--v","func":"fixture.go:12:7 func-lit","runs":[{"d":[[false],[true]],"end":"return","marks":[11]}],"scope":"func"}
{"fixture":"k--v","func":"fixture.go:3:6 f","runs":[{"d":[[false],[true]],"end":"return","marks":[1,2]}],"scope":"func"}
`
	if string(cfg) != want {
		t.Errorf("cfg\n%s", cfg)
	}
	// a mark whose function the run did not call is an error
	bad := run(false)
	bad.Calls, bad.Acts = calls[:1], bad.Acts[:1]
	if _, err := Projections([]byte(probedSrc), []rt.Run{bad}); err == nil {
		t.Error("mark of a function that was not called: want an error")
	}
	// a mark on the line that opens a body cannot be told apart
	if _, err := funcOfLine([]funcSpan{{"x", 3, 8}}, 3); err == nil {
		t.Error("mark on a brace line: want an error")
	}
}

func TestCallsOfFixture(t *testing.T) {
	runs := []rt.Run{
		{Marks: []int{}, Lines: []int{}, End: "return", Answered: []bool{false}, Calls: []rt.Call{{Callee: "fixture.go:5:6 fixture"}, {File: "fixture.go", Line: 12, Callee: "fixture.go:9:6 g"}}},
	}
	_, calls, err := Fixture(GoLang, "k--v", src, rowOf(), [][]rt.Run{runs})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"callee":"fixture.go:9:6 g","fixture":"k--v","implicit":false,"site":"fixture.go:12:2"}` + "\n"; string(calls) != want {
		t.Errorf("calls %s", calls)
	}
}

// TestTakeTwiceMatchesCommitted takes the truth twice (Same) and compares it with the
// committed truth/go. It builds the fixtures, so it needs the go tool.
func TestTakeTwiceMatchesCommitted(t *testing.T) {
	root := filepath.Join("..", "..")
	a, err := Take(root, GoLang)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Take(root, GoLang)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(a, b); err != nil {
		t.Fatal(err)
	}
	for n, want := range a {
		got, err := os.ReadFile(filepath.Join(root, "truth", "go", n))
		if err != nil || string(got) != string(want) {
			t.Errorf("%s: committed truth differs (err %v)", n, err)
		}
	}
}

func rowOf() table.Row { return table.Row{} }

const deferSrc = `package main

func f() {
	defer g()
	fn := g
	if x {
		panic("p")
	}
	if y {
		return
	}
	fn()
}
`

func TestResolveDefer(t *testing.T) {
	// the panic call, the return statement and the closing brace are the sites of a deferred call
	for line, col := range map[int]int{7: 3, 10: 3, 13: 1} {
		got, err := Resolve([]byte(deferSrc), []string{"defer"}, []Edge{{Line: line, Callee: "x g", Stmt: 4}})
		if err != nil || got[0].Col != col || !got[0].Implicit || got[0].Kind != "defer" {
			t.Errorf("line %d: got %+v, %v", line, got, err)
		}
	}
	// a call to another function on the line is not the deferred call's site
	if _, err := Resolve([]byte(deferSrc), nil, []Edge{{Line: 4, Callee: "x h"}}); err == nil {
		t.Error("want an error: line 4 calls g, not h")
	}
	if _, err := Resolve([]byte(deferSrc), nil, []Edge{{Line: 7, Callee: "x g", Stmt: 4}}); err == nil {
		t.Error("want an error: an unlisted implicit call")
	}
	// a direct call through a function variable stays explicit
	if got, err := Resolve([]byte(deferSrc), nil, []Edge{{Line: 12, Callee: "x g"}}); err != nil || got[0].Implicit || got[0].Col != 2 {
		t.Errorf("fn(): got %+v, %v", got, err)
	}
}

// Regression: a deferred call is told from an explicit one by the stmt the probe saw.
const sameLineSrc = `package main

func f() int {
	fn := g
	defer g(); return fn()
}

func h() {
	defer g(); g()
}
`

func TestResolveDeferredAndExplicitOnOneLine(t *testing.T) {
	// `return fn()` is a call through a variable: explicit; the deferred g is implicit at the return
	edges := []Edge{{Line: 5, Callee: "x g"}, {Line: 5, Callee: "x g", Stmt: 5}}
	got, err := Resolve([]byte(sameLineSrc), []string{"defer"}, edges)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Implicit || got[0].Col != 20 || !got[1].Implicit || got[1].Col != 13 || got[1].Kind != "defer" || got[1].StmtCol != 2 {
		t.Errorf("got %+v", got)
	}
	// `defer g(); g()` (the deferred call runs at the closing brace): the defer statement's own call is not the explicit call of the line
	got, err = Resolve([]byte(sameLineSrc), []string{"defer"}, []Edge{{Line: 9, Callee: "x g"}, {Line: 10, Callee: "x g", Stmt: 9}})
	if err != nil || got[0].Implicit || got[0].Col != 13 || !got[1].Implicit || got[1].StmtCol != 2 {
		t.Errorf("got %+v, %v", got, err)
	}
}

// A recursive function keeps its activations joined and has no end; a callee that
// panics has its own end, apart from the one that returned.
func TestProjectionJoinedAndEnds(t *testing.T) {
	const f, g = "fixture.go:3:6 f", "fixture.go:10:6 g"
	run := func(end string, nested bool) rt.Run {
		return rt.Run{Marks: []int{10, 10}, Lines: []int{11, 11}, End: "return", Answered: []bool{}, Acts: []rt.Act{
			{Callee: f, End: "return"}, {Callee: g, Entry: 0, End: "return"}, {Callee: g, Entry: 1, End: end, Nested: nested}}}
	}
	proj, err := Projections([]byte(probedSrc), []rt.Run{run("panic", false)})
	if err != nil {
		t.Fatal(err)
	}
	if got := proj[g]; len(got) != 2 || got[0].End != "panic" || got[1].End != "return" {
		t.Errorf("one sequence per activation, each with its end: %+v", got)
	}
	proj, err = Projections([]byte(probedSrc), []rt.Run{run("return", true)})
	if err != nil {
		t.Fatal(err)
	}
	if got := proj[g]; len(got) != 1 || got[0].End != "" || !reflect.DeepEqual(got[0].Marks, []int{10, 10}) {
		t.Errorf("recursion joined: %+v", got)
	}
	if j := Joined([]rt.Run{run("return", true)}); !j[g] || j[f] {
		t.Errorf("joined %v", j)
	}
}

const initSrc = `package main

var a = f()

var (
	b = func() int {
		return g()
	}
)

func init() {
}

func f() int {
	return 1
}

func g() int {
	return 2
}
`

func TestResolveInit(t *testing.T) {
	edges := []Edge{
		{Line: 0, Callee: "fixture.go:11:6 init", Init: true},
		{Line: 3, Callee: "fixture.go:14:6 f", Init: true},
		{Line: 7, Callee: "fixture.go:18:6 g"}, // a call in a function literal of an initializer: explicit
	}
	got, err := Resolve([]byte(initSrc), []string{"init-func", "var-init"}, edges)
	if err != nil {
		t.Fatal(err)
	}
	if r := got[0]; r.Line != 11 || r.Col != 6 || !r.Implicit || r.Kind != "init-func" {
		t.Errorf("init function: %+v", r)
	}
	if r := got[1]; r.Col != 9 || r.Stmt != 3 || r.StmtCol != 5 || !r.Implicit || r.Kind != "var-init" {
		t.Errorf("var initializer: %+v", r)
	}
	if r := got[2]; r.Col != 10 || r.Implicit {
		t.Errorf("call in a function literal: %+v", r)
	}
	if _, err := Resolve([]byte(initSrc), []string{"var-init"}, edges[:1]); err == nil || !strings.Contains(err.Error(), "does not list it") {
		t.Errorf("an init function observed but init-func not listed: %v", err)
	}
	if _, err := Resolve([]byte(initSrc), []string{"var-init", "init-func"}, edges[1:2]); err == nil || !strings.Contains(err.Error(), "listed but not observed") {
		t.Errorf("init-func listed, not observed: %v", err)
	}
}

// The runtime reports the line of a call's parenthesis, which for a function literal called at once is the line of `}()`.
func TestResolveFuncLitCalledAtOnce(t *testing.T) {
	const s = "package main\n\nfunc f() {\n\tfunc() {\n\t}()\n}\n"
	got, err := Resolve([]byte(s), nil, []Edge{{Line: 5, Callee: "fixture.go:4:7 func-lit"}})
	if err != nil || got[0].Col != 2 || got[0].Implicit {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestResolveImportInit(t *testing.T) {
	const s = "package main\n\nimport (\n\t_ \"example.com/m/fixtures/go/x/dep\"\n)\n"
	got, err := Resolve([]byte(s), []string{"import-init"}, []Edge{{Callee: "dep/dep.go:5:6 init", Init: true}})
	if err != nil || got[0].Line != 4 || got[0].Col != 2 || got[0].Kind != "import-init" || !got[0].Implicit {
		t.Errorf("got %+v, %v", got, err)
	}
	if _, err := Resolve([]byte(s), []string{"import-init"}, []Edge{{Callee: "other/o.go:5:6 init", Init: true}}); err == nil || !strings.Contains(err.Error(), "0 imports") {
		t.Errorf("an init of a package that is not imported: %v", err)
	}
}

const goSrc = `package main

func f() {
	go g()
	go func() {
	}()
}
`

func TestResolveGo(t *testing.T) {
	// the go statement, not its call, is the site of the goroutine's first call
	for line, col := range map[int]int{4: 2, 5: 2} {
		got, err := Resolve([]byte(goSrc), []string{"go"}, []Edge{{Line: line, Callee: "x g"}})
		if err != nil || got[0].Col != col || !got[0].Implicit || got[0].Kind != "go" {
			t.Errorf("line %d: got %+v, %v", line, got, err)
		}
	}
	if _, err := Resolve([]byte(goSrc), nil, []Edge{{Line: 4, Callee: "x g"}}); err == nil {
		t.Error("want an error: an unlisted implicit call")
	}
}

func TestResolveFuncFieldCallIsExplicit(t *testing.T) {
	const s = `package main

type svc struct{ fn func(int) }

func main() {
	x := svc{fn: func(int) {}}
	x.fn(1)
}
`
	got, err := Resolve([]byte(s), nil, []Edge{{Line: 7, Callee: "fixture.go:6:16 main.func1"}})
	if err != nil {
		t.Fatal(err)
	}
	if r := got[0]; r.Implicit || r.Line != 7 || r.Col != 2 {
		t.Errorf("got %+v", r)
	}
}
