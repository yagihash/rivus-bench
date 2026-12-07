package truthdiff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

const golden = `{
  "schema": 1,
  "old": "WORKTREE",
  "new": "WORKTREE",
  "toolchains": {},
  "summary": [
    {
      "kind": "flow",
      "added": 1,
      "removed": 1,
      "moved": 0,
      "verdict": 1,
      "fields": 0
    }
  ],
  "changes": [
    {
      "kind": "flow",
      "lang": "go",
      "fixture": "f",
      "class": "added",
      "count": 1,
      "keys": [
        "go/f/3"
      ]
    },
    {
      "kind": "flow",
      "lang": "go",
      "fixture": "f",
      "class": "removed",
      "count": 1,
      "keys": [
        "go/f/2"
      ]
    },
    {
      "kind": "flow",
      "lang": "go",
      "fixture": "f",
      "class": "verdict",
      "count": 1,
      "keys": [
        "go/f/1"
      ],
      "fields": {
        "go/f/1": {
          "flow": [
            true,
            false
          ]
        }
      }
    }
  ]
}
`

func TestWriteJSON(t *testing.T) {
	o := flowTree(t, `{"id":"1","flow":true,"implicit":false}`+"\n"+`{"id":"2","flow":true,"implicit":false}`+"\n")
	n := flowTree(t, `{"id":"1","flow":false,"implicit":false}`+"\n"+`{"id":"3","flow":true,"implicit":false}`+"\n")
	run := func() string {
		cs, err := Diff(o, n, []string{"flow"})
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := WriteJSON(&b, Report{Old: "WORKTREE", New: "WORKTREE", Kinds: []string{"flow"}, Changes: cs}); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	a := run()
	if a != run() {
		t.Error("two runs differ")
	}
	if a != golden {
		t.Errorf("golden mismatch:\n%s", a)
	}
}

func TestSummaryListsReal(t *testing.T) {
	for _, tag := range []string{"v0.2.0", "v0.3.0", "v0.3.1", "v0.4.0"} {
		if err := exec.Command("git", "rev-parse", "--verify", "-q", tag+"^{tree}").Run(); err != nil {
			t.Skipf("no tag %s", tag)
		}
	}
	for _, c := range []struct {
		old, new     string
		added, moved int
	}{{"v0.2.0", "v0.3.0", 403, 0}, {"v0.3.1", "v0.4.0", 2, 3}} {
		cs, err := Diff(GitTree{Ref: c.old, Dir: "../.."}, GitTree{Ref: c.new, Dir: "../.."}, []string{"lists"})
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := WriteJSON(&buf, Report{Old: c.old, New: c.new, Kinds: []string{"lists"}, Changes: cs}); err != nil {
			t.Fatal(err)
		}
		var rep struct {
			Summary []struct {
				Kind                                   string
				Added, Removed, Moved, Verdict, Fields int
			}
		}
		if err := json.Unmarshal(buf.Bytes(), &rep); err != nil {
			t.Fatal(err)
		}
		if len(rep.Summary) != 1 || rep.Summary[0].Kind != "lists" {
			t.Fatalf("summary %+v", rep.Summary)
		}
		s := rep.Summary[0]
		if s.Added != c.added || s.Moved != c.moved || s.Added+s.Removed+s.Moved+s.Verdict+s.Fields != len(cs) {
			t.Fatalf("%s -> %s: %+v, %d changes", c.old, c.new, s, len(cs))
		}
		var md bytes.Buffer
		if err := WriteMarkdown(&md, Report{Old: c.old, New: c.new, Kinds: []string{"lists"}, Changes: cs}); err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf("| lists | %d | 0 | %d |", c.added, c.moved)
		if !strings.Contains(md.String(), want) || strings.Contains(md.String(), "| bodiless |") {
			t.Fatalf("md lacks %q:\n%.600s", want, md.String())
		}
	}
}
