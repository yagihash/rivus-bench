package table

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func designText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestFlowReasonsInDesign: the table of flow_reason values in docs/DESIGN.md §4.1 is FlowReasons plus the derived `n/a`.
func TestFlowReasonsInDesign(t *testing.T) {
	s := designText(t)
	_, rest, ok := strings.Cut(s, "| `flow_reason` | meaning |")
	if !ok {
		t.Fatal("no flow_reason table in DESIGN.md")
	}
	var got []string
	for _, l := range strings.Split(rest, "\n")[2:] { // skip the rest of the header line and the |---| line
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "|") {
			break
		}
		v, _, _ := strings.Cut(strings.TrimPrefix(l, "| `"), "`")
		got = append(got, v)
	}
	want := append(append([]string{}, FlowReasons...), "n/a")
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("DESIGN.md §4.1 lists flow_reason values %v, the code has %v", got, want)
	}
}

// TestImplicitKindsInDesign: every implicit-call kind that a Go or Dart row lists is named (in backticks) in docs/DESIGN.md.
// The Rust kinds have their own, stricter check (harness/truth, the table of §2.6).
func TestImplicitKindsInDesign(t *testing.T) {
	s := designText(t)
	for _, lang := range []string{"go", "dart"} {
		rows, err := LoadDir(filepath.Join("..", "..", "templates", lang, "rows"))
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			for _, k := range r.ExpectedKinds() {
				if !strings.Contains(s, "`"+k+"`") {
					t.Errorf("%s: %s lists the implicit-call kind %q, which docs/DESIGN.md does not name", lang, r.ID(), k)
				}
			}
		}
	}
}

// TestMetaKeysInDesign: every key of a committed truth/<lang>/_meta.json is named in the §3 text of docs/DESIGN.md.
func TestMetaKeysInDesign(t *testing.T) {
	s := designText(t)
	_, s, _ = strings.Cut(s, "\n## 3. The truth format")
	s, _, _ = strings.Cut(s, "\n## 4.")
	for _, lang := range []string{"go", "dart", "rust"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "truth", lang, "_meta.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		for k := range m {
			if !strings.Contains(s, "`"+k+"`") {
				t.Errorf("truth/%s/_meta.json has the key %q, which §3 of docs/DESIGN.md does not name", lang, k)
			}
		}
	}
}
