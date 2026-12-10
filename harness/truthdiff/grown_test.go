package truthdiff

import (
	"encoding/json"
	"testing"
)

func stdCell(fields map[string]any) Row {
	f := map[string]any{"state": "template", "reason": "", "flow": true}
	for k, v := range fields {
		f[k] = v
	}
	return Row{Kind: "coverage", Lang: "rust", Fixture: "collections", Key: "rust-std-collections--map-value-write", Fields: f}
}

func num(n int) json.Number { return json.Number(itoa(n)[1:]) }

func TestGrownCell(t *testing.T) {
	trail := fakeGit{
		log: map[string][]Commit{"stdlib/rust/truth/collections.*": {mergeCommit("m", 7, "feat: x")}},
		pr:  map[string][]string{"m": {"feat: x\n\nTruth-Reason: template-fix\n"}},
	}
	plain := fakeGit{log: map[string][]Commit{"stdlib/rust/truth/collections.*": {mergeCommit("m", 8, "feat: x")}}}
	for _, tc := range []struct {
		name     string
		o, n     map[string]any
		g        GitLog
		want     string
		wantPR   int
		wantDiff string
	}{
		{"rows grow", map[string]any{"rows": num(9)}, map[string]any{"rows": num(11)}, nil, NewVariant, 0, Fields},
		{"rows grow, feat PR is not a reason", map[string]any{"rows": num(9)}, map[string]any{"rows": num(11)}, plain, NewVariant, 8, Fields},
		{"rows grow, Truth-Reason wins", map[string]any{"rows": num(9)}, map[string]any{"rows": num(11)}, trail, TemplateFix, 7, Fields},
		{"carry gains a value", map[string]any{"rows": num(2), "carry": "whole"}, map[string]any{"rows": num(3), "carry": "part/whole"}, nil, NewVariant, 0, Fields},
		{"carry only", map[string]any{"carry": "whole"}, map[string]any{"carry": "derived/whole"}, nil, NewVariant, 0, Fields},
		{"rows shrink", map[string]any{"rows": num(11)}, map[string]any{"rows": num(9)}, nil, Unknown, 0, Fields},
		{"carry loses a value", map[string]any{"rows": num(2), "carry": "part/whole"}, map[string]any{"rows": num(3), "carry": "whole"}, nil, Unknown, 0, Fields},
		{"carry swapped", map[string]any{"carry": "whole"}, map[string]any{"carry": "part"}, nil, Unknown, 0, Fields},
		{"other field", map[string]any{"rows": num(2), "reason": "a"}, map[string]any{"rows": num(3), "reason": "b"}, nil, Unknown, 0, Fields},
		{"verdict change", map[string]any{"rows": num(2), "flow": true}, map[string]any{"rows": num(3), "flow": false}, nil, Unknown, 0, Verdict},
	} {
		k := kinds["coverage"]
		c, ok := Compare(k, stdCell(tc.o), stdCell(tc.n))
		if !ok || c.Class != tc.wantDiff {
			t.Fatalf("%s: class %q ok %v", tc.name, c.Class, ok)
		}
		got := classify(t, c, Context{Git: tc.g})
		if got.Reason != tc.want || got.PR != tc.wantPR {
			t.Errorf("%s: %s #%d, want %s #%d", tc.name, got.Reason, got.PR, tc.want, tc.wantPR)
		}
	}
}
