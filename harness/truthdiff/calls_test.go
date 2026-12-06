package truthdiff

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

func callRowText(site, callee string, extra string) string {
	return fmt.Sprintf(`{"callee":%q,"fixture":"f","implicit":false,"site":%q%s}`+"\n", callee, site, extra)
}

func callsTree(t *testing.T, rows ...string) Tree {
	return tree(t, map[string]string{"truth/go/f.calls.jsonl": strings.Join(rows, "")})
}

func callsDiff(t *testing.T, o, n Tree) []Change {
	t.Helper()
	cs, err := Diff(o, n, []string{"calls"})
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func count(cs []Change, class string) int {
	n := 0
	for _, c := range cs {
		if c.Class == class {
			n++
		}
	}
	return n
}

func TestParsePos(t *testing.T) {
	p, name, err := ParseCallee("fixture.dart:9:3 Box")
	if err != nil || p != (Pos{"fixture.dart", 9, 3}) || name != "Box" {
		t.Fatalf("%v %v %v", p, name, err)
	}
	if _, err := ParsePos("x:1"); err == nil {
		t.Fatal("want error")
	}
}

func TestCallsInsertedLinesAreMoved(t *testing.T) {
	o := callsTree(t, callRowText("fixture.go:10:2", "fixture.go:5:6 g", ""), callRowText("fixture.go:11:2", "fixture.go:5:6 g", ""))
	n := callsTree(t, callRowText("fixture.go:13:2", "fixture.go:8:6 g", ""), callRowText("fixture.go:14:2", "fixture.go:8:6 g", ""))
	cs := callsDiff(t, o, n)
	if len(cs) != 2 || count(cs, Moved) != 2 {
		t.Fatalf("%+v", cs)
	}
}

func TestCallsChangedCallee(t *testing.T) {
	o := callsTree(t, callRowText("fixture.go:10:2", "fixture.go:5:6 g", ""))
	n := callsTree(t, callRowText("fixture.go:10:2", "fixture.go:5:6 h", ""))
	cs := callsDiff(t, o, n)
	if len(cs) != 2 || count(cs, Added) != 1 || count(cs, Removed) != 1 || cs[0].Ambiguous || cs[1].Ambiguous {
		t.Fatalf("%+v", cs)
	}
}

func TestCallsGainedRowIsAmbiguous(t *testing.T) {
	o := callsTree(t, callRowText("fixture.go:10:2", "fixture.go:5:6 g", ""), callRowText("fixture.go:20:2", "fixture.go:5:6 g", ""))
	n := callsTree(t, callRowText("fixture.go:11:2", "fixture.go:5:6 g", ""), callRowText("fixture.go:15:2", "fixture.go:5:6 g", ""), callRowText("fixture.go:21:2", "fixture.go:5:6 g", ""))
	cs := callsDiff(t, o, n)
	if len(cs) != 5 || count(cs, Added) != 3 || count(cs, Removed) != 2 {
		t.Fatalf("%+v", cs)
	}
	for _, c := range cs {
		if !c.Ambiguous {
			t.Fatalf("not ambiguous: %+v", c)
		}
	}
}

func TestCallsRankIsNumeric(t *testing.T) {
	var o, n []string
	for i := 1; i <= 30; i++ {
		o = append(o, callRowText(fmt.Sprintf("fixture.go:%d:2", i*3), "fixture.go:5:6 g", ""))
		n = append(n, callRowText(fmt.Sprintf("fixture.go:%d:2", i*3+4), "fixture.go:5:6 g", ""))
	}
	// the last new row also changes a field: paired by rank, so "fields", not add+remove
	n[29] = callRowText("fixture.go:94:2", "fixture.go:5:6 g", `,"derived":"static"`)
	cs := callsDiff(t, callsTree(t, o...), callsTree(t, n...))
	if len(cs) != 30 || count(cs, Moved) != 29 || count(cs, Fields) != 1 {
		t.Fatalf("moved %d fields %d total %d", count(cs, Moved), count(cs, Fields), len(cs))
	}
}

func TestCallsRealV040ToV050(t *testing.T) {
	for _, tag := range []string{"v0.4.0", "v0.5.0"} {
		if err := exec.Command("git", "-C", "../..", "rev-parse", "--verify", "-q", tag+"^{tree}").Run(); err != nil {
			t.Skip("tag absent: " + tag)
		}
	}
	cs, err := Diff(GitTree{Ref: "v0.4.0", Dir: "../.."}, GitTree{Ref: "v0.5.0", Dir: "../.."}, []string{"calls"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 116 || count(cs, Added) != 116 {
		t.Fatalf("got %d changes, %d added", len(cs), count(cs, Added))
	}
	// the rows were added with derived: static; read the new tree to check.
	rows, err := readCalls(GitTree{Ref: "v0.5.0", Dir: "../.."})
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]Row{}
	for _, r := range rows {
		byKey[r.Key] = r
	}
	for _, c := range cs {
		if byKey[c.Key].Fields["derived"] != "static" {
			t.Fatalf("%s: derived is not static", c.Key)
		}
	}
}
