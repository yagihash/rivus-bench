package truth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
)

const dartSrc = `void f() {
  g();
  var s = '$x';
  a.b<int>(1);
}
`

func TestResolveDartExplicitAndFailures(t *testing.T) {
	edges := []dartEdge{
		{Edge{Line: 2, Callee: "fixture.dart:9:6 g", Via: "", ViaEntry: ""}, 3},
		{Edge{Line: 4, Callee: "fixture.dart:9:6 T.b", Via: "", ViaEntry: ""}, 5},
	}
	res, err := ResolveDart([]byte(dartSrc), nil, edges)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || res[0].Implicit || res[1].Implicit || res[1].Col != 5 {
		t.Fatalf("%+v", res)
	}
	// an implicit call needs a listed kind, and a listed kind needs an observed call
	if _, err := ResolveDart([]byte(dartSrc), nil, []dartEdge{{Edge{Line: 3, Callee: "fixture.dart:9:6 toString", Via: "std", ViaEntry: "String.toString"}, 11}}); err == nil {
		t.Error("an implicit call with no listed kind passed")
	}
	if _, err := ResolveDart([]byte(dartSrc), []string{"nope"}, nil); err == nil {
		t.Error("an unknown kind passed")
	}
	dartConstructs["t-getter"] = func(text string, _ Edge) bool { return strings.HasPrefix(text, "'$x'") }
	defer delete(dartConstructs, "t-getter")
	if _, err := ResolveDart([]byte(dartSrc), []string{"t-getter"}, nil); err == nil {
		t.Error("a listed kind that is not observed passed")
	}
	res, err = ResolveDart([]byte(dartSrc), []string{"t-getter"}, []dartEdge{{Edge{Line: 3, Callee: "fixture.dart:9:6 T.toString", Via: "std", ViaEntry: "StringBuffer.write"}, 11}})
	if err != nil || !res[0].Implicit || res[0].Kind != "t-getter" || res[0].Col != 11 {
		t.Fatalf("%+v %v", res, err)
	}
}

func dartRuns(marks []int, end string, ans ...bool) rt.Run {
	return rt.Run{Marks: marks, End: end, Answered: ans, Calls: []rt.Call{{Callee: "fixture.dart:1:6 f"}}}
}

func TestDartFixtureModes(t *testing.T) {
	a := []rt.Run{dartRuns([]int{1}, "throw", false), dartRuns([]int{1, 2}, "return", true)}
	cfg, _, err := DartFixture("x--y", "", table.Row{}, a, a)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg), "modes") {
		t.Errorf("equal modes recorded as modes: %s", cfg)
	}
	b := []rt.Run{{Marks: []int{1, 2}, End: "return", Answered: []bool{}, Calls: a[0].Calls}}
	cfg, _, err = DartFixture("x--y", "", table.Row{}, a, b)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"fixture":"x--y","func":"fixture.dart:1:6 f","modes":{"asserts":[{"d":[[false]],"end":"throw","marks":[1]},{"d":[[true]],"end":"return","marks":[1,2]}],"no_asserts":[{"d":[[]],"end":"return","marks":[1,2]}]},"runs":[{"d":[[false]],"end":"throw","marks":[1]},{"d":[[true]],"end":"return","marks":[1,2]}]}` + "\n"
	if string(cfg) != want {
		t.Errorf("got  %s\nwant %s", cfg, want)
	}
}

// TestTakeDartAssert takes the truth of a fixture whose assert changes the control flow.
func TestTakeDartAssert(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	root := t.TempDir()
	put := func(name, content string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rtSrc, err := os.ReadFile("../rt/dart/rt.dart")
	if err != nil {
		t.Fatal(err)
	}
	put("harness/rt/dart/rt.dart", string(rtSrc))
	put("grammar/dart/pubspec.yaml", "environment:\n  sdk: ^3.14.0\n")
	put("templates/dart/table.json", `[{"kind":"AssertStatement","variant":"-","split":"hand","source":"grammar","state":"template","reason":"","template":"x","implicit_calls":[],"fresh_process":true}]`)
	put("fixtures/dart/assertstatement/fixture.dart", "import '../../../harness/rt/dart/rt.dart';\n\nvoid fixture() {\n  p('fixture.dart:3:6 fixture');\n  t(1);\n  assert(d());\n  t(2);\n}\n")
	put("fixtures/dart/assertstatement/main.dart", "import '../../../harness/rt/dart/rt.dart';\nimport 'fixture.dart';\n\nFuture<void> main(List<String> args) => runDriver(args, fixture);\n")
	files, err := TakeDart(root)
	if err != nil {
		t.Fatal(err)
	}
	cfg := string(files["assertstatement.cfg.jsonl"])
	for _, w := range []string{`"modes":{"asserts":[`, `"no_asserts":[{"d":[[]],"end":"return","marks":[1,2]}]`, `"runs":[{"d":[[false]],"end":"throw","marks":[1]}`} {
		if !strings.Contains(cfg, w) {
			t.Errorf("cfg lacks %s: %s", w, cfg)
		}
	}
}

// TestTakeDartMatchesCommitted takes the committed Dart truth again, twice.
func TestTakeDartMatchesCommitted(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	root := filepath.Join("..", "..")
	a, err := TakeDart(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := TakeDart(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(a, b); err != nil {
		t.Fatal(err)
	}
	for n, want := range a {
		got, err := os.ReadFile(filepath.Join(root, "truth", "dart", n))
		if err != nil || string(got) != string(want) {
			t.Errorf("%s: committed truth differs (err %v)", n, err)
		}
	}
}
