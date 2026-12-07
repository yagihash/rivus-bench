package truthdiff

import (
	"os/exec"
	"strings"
	"testing"
)

func keyCheck(t *testing.T, o, n map[string]string, allow []KeyChange) []Change {
	t.Helper()
	cs, err := Diff(tree(t, o), tree(t, n), []string{"flow", "calls"})
	if err != nil {
		t.Fatal(err)
	}
	return RemovedKeys(cs, allow)
}

const keyFlowOld = `{"fixture":"f","id":"x","flow":true,"func":"a","implicit":false,"sink":"fixture.go:5:1","source":"fixture.go:3:1"}` + "\n"

func TestRemovedKeyFails(t *testing.T) {
	got := keyCheck(t, map[string]string{"truth/go/f.flow.jsonl": keyFlowOld}, map[string]string{"truth/go/f.flow.jsonl": ""}, nil)
	if len(got) != 1 || got[0].Key != "go/f/x" {
		t.Fatalf("got %+v", got)
	}
}

func TestAllowedRemovalPasses(t *testing.T) {
	o := map[string]string{"truth/go/f.flow.jsonl": keyFlowOld}
	n := map[string]string{"truth/go/f.flow.jsonl": ""}
	for _, e := range []KeyChange{{Kind: "flow", Lang: "go", Fixture: "f"}, {Kind: "flow", Lang: "go", Fixture: "f", ID: "x"}} {
		e.Reason = "r"
		if got := keyCheck(t, o, n, []KeyChange{e}); len(got) != 0 {
			t.Fatalf("%+v: got %+v", e, got)
		}
	}
}

func TestUnmatchedEntryIgnored(t *testing.T) {
	o := map[string]string{"truth/go/f.flow.jsonl": keyFlowOld}
	allow := []KeyChange{{Kind: "flow", Lang: "go", Fixture: "f", ID: "y", Reason: "r"}, {Kind: "cfg", Lang: "go", Fixture: "f", Reason: "r"}}
	if got := keyCheck(t, o, o, allow); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
	if got := keyCheck(t, o, map[string]string{"truth/go/f.flow.jsonl": ""}, allow); len(got) != 1 {
		t.Fatalf("an entry for another id covered the removal: %+v", got)
	}
}

func TestMovedRowPasses(t *testing.T) {
	call := func(line string) map[string]string {
		return map[string]string{"truth/go/f.calls.jsonl": `{"site":"fixture.go:` + line + `:2","callee":"fixture.go:` + line + `:9 g","implicit":false,"kind":"static"}` + "\n"}
	}
	if got := keyCheck(t, call("4"), call("7"), nil); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestShapeSurplusCountsAsRemoved(t *testing.T) {
	two := `{"site":"fixture.go:4:2","callee":"fixture.go:4:9 g","implicit":false,"kind":"static"}` + "\n" +
		`{"site":"fixture.go:5:2","callee":"fixture.go:5:9 g","implicit":false,"kind":"static"}` + "\n"
	one := `{"site":"fixture.go:6:2","callee":"fixture.go:6:9 g","implicit":false,"kind":"static"}` + "\n"
	got := keyCheck(t, map[string]string{"truth/go/f.calls.jsonl": two}, map[string]string{"truth/go/f.calls.jsonl": one}, nil)
	if len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
}

func TestV020ToWorktreePasses(t *testing.T) {
	if err := exec.Command("git", "rev-parse", "--verify", "--quiet", "v0.2.0^{commit}").Run(); err != nil {
		t.Skip("tag v0.2.0 is absent")
	}
	allow, err := LoadKeyChanges("../../release/key-changes.json")
	if err != nil {
		t.Fatal(err)
	}
	cs, err := Diff(GitTree{Ref: "v0.2.0", Dir: "../.."}, DirTree{"../.."}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, c := range RemovedKeys(cs, allow) {
		ids = append(ids, c.Kind+" "+c.Key)
	}
	if len(ids) != 0 {
		t.Fatalf("keys lost since v0.2.0: %s", strings.Join(ids, ", "))
	}
}
