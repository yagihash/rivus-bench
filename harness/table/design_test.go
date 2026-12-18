package table

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func designText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "SPEC.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestFlowReasonsInDesign: the table of flow_reason values in docs/SPEC.md §4 is FlowReasons plus the derived `n/a`.
func TestFlowReasonsInDesign(t *testing.T) {
	s := designText(t)
	_, rest, ok := strings.Cut(s, "| `flow_reason` | meaning |")
	if !ok {
		t.Fatal("no flow_reason table in SPEC.md")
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
		t.Errorf("SPEC.md §4 lists flow_reason values %v, the code has %v", got, want)
	}
}

// TestImplicitKindsInDesign: every implicit-call kind that a Go or Dart row lists is named (in backticks) in docs/SPEC.md.
// The Rust kinds have their own, stricter check (harness/truth, the table of §3).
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
					t.Errorf("%s: %s lists the implicit-call kind %q, which docs/SPEC.md does not name", lang, r.ID(), k)
				}
			}
		}
	}
}

// TestMetaKeysInDesign: every key of a committed truth/<lang>/_meta.json is named in the §2 text of docs/SPEC.md.
func TestMetaKeysInDesign(t *testing.T) {
	s := designText(t)
	_, s, _ = strings.Cut(s, "\n## 2. The truth files")
	s, _, _ = strings.Cut(s, "\n## 3.")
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
				t.Errorf("truth/%s/_meta.json has the key %q, which §2 of docs/SPEC.md does not name", lang, k)
			}
		}
	}
}

// TestCountsInDesign: in SPEC §11 Counts, the parts of the existing cells add up to them, and they and the axes add up to the cells per language.
func TestCountsInDesign(t *testing.T) {
	m := regexp.MustCompile("has (\\d+) cells: (\\d+) existing \\(([^)]*)\\) plus ([^.]*)\\.").FindStringSubmatch(designText(t))
	if m == nil {
		t.Fatal("the Counts sentence of SPEC §11 was not found")
	}
	sum := func(text string) (n int) {
		for _, d := range regexp.MustCompile(`\b\d+\b`).FindAllString(text, -1) {
			v, _ := strconv.Atoi(d)
			n += v
		}
		return n
	}
	cells, existing := sum(m[1]), sum(m[2])
	if got := sum(m[3]); got != existing {
		t.Errorf("the parts of the %d existing cells add up to %d", existing, got)
	}
	if got := existing + sum(m[4]); got != cells {
		t.Errorf("the existing cells and the axes add up to %d, not %d", got, cells)
	}
}
