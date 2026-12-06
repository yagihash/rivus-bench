package truthdiff

import (
	"bytes"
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
