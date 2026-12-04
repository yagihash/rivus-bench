// Package traps checks the source: trap rows of templates/<lang>/rows against the committed fixtures and truth.
//
// A trap row names the fixtures that show it and a regexp (grep); the test greps each fixture's
// own code for the regexp (the probe wrapper that harness generate adds, with its try / catch /
// rethrow / finally, is cut off first). It also checks the row's implicit_calls against the calls
// truth: every kind a trap row lists is an implicit call (implicit: true) of that kind in the
// committed truth/<lang>/<fixture>.calls.jsonl of every fixture the row names (Go: its own fixture), so the trap shows
// in what the run saw, not only in the source.
package traps

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

var (
	importLine  = regexp.MustCompile(`(?m)^import .*$`)
	lineComment = regexp.MustCompile(`(?m)//.*$`)
)

// code returns the fixture's own code: no comments, no probe wrapper.
func code(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := importLine.ReplaceAllString(string(b), "")
	s = lineComment.ReplaceAllString(s, "")
	s = gen.ProbeHead.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, gen.ProbeTail, "}")
	// a changed wrapper must not make the trap checks pass on every fixture
	if strings.Contains(s, "pe($a,") {
		t.Fatalf("%s: probe wrapper left after stripping (did harness/gen change it?)", path)
	}
	return s
}

const root = "../.."

var langs = []string{"dart", "go"}

// trapRows are the source: trap rows of templates/<lang>/rows.
func trapRows(t *testing.T, lang string) []table.Row {
	rows, err := table.LoadDir(filepath.Join(root, "templates", lang, "rows"))
	if err != nil {
		t.Fatal(err)
	}
	var out []table.Row
	for _, r := range rows {
		if r.Source == "trap" {
			out = append(out, r)
		}
	}
	return out
}

// fixtureIDs are the fixtures that show a trap row: those it names, or its own.
func fixtureIDs(r table.Row) []string {
	if r.Pointer() {
		return r.Fixtures
	}
	return []string{gen.ID(r)}
}

// TestTrapsPresent (Dart): every trap row that points at fixtures names fixtures that exist and whose
// own code matches the row's grep.
func TestTrapsPresent(t *testing.T) {
	traps := trapRows(t, "dart")
	if len(traps) == 0 {
		t.Fatal("no trap rows in templates/dart/rows")
	}
	for _, r := range traps {
		if !r.Pointer() {
			continue
		}
		if r.Grep == "" {
			t.Errorf("trap %s: no grep", r.Kind)
			continue
		}
		re, err := regexp.Compile(r.Grep)
		if err != nil {
			t.Errorf("trap %s: %v", r.Kind, err)
			continue
		}
		for _, f := range r.Fixtures {
			path := filepath.Join(root, "fixtures", "dart", f, "fixture.dart")
			if _, err := os.Stat(path); err != nil {
				t.Errorf("trap %s: fixture %s does not exist", r.Kind, f)
				continue
			}
			if !re.MatchString(code(t, path)) {
				t.Errorf("trap %s: fixture %s does not contain the trap's syntax %s", r.Kind, f, r.Grep)
			}
		}
	}
}

// implicitKinds returns the kinds of the implicit calls in a fixture's committed calls truth.
func implicitKinds(t *testing.T, lang, fixture string) map[string]bool {
	f, err := os.Open(filepath.Join(root, "truth", lang, fixture+".calls.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	kinds := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var c struct {
			Implicit bool   `json:"implicit"`
			Kind     string `json:"kind"`
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatalf("%s: %v", fixture, err)
		}
		if c.Implicit {
			kinds[c.Kind] = true
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return kinds
}

// TestTrapsImplicitCalls: the implicit calls a trap row expects are in the calls truth of each of its fixtures.
func TestTrapsImplicitCalls(t *testing.T) {
	for _, lang := range langs {
		for _, r := range trapRows(t, lang) {
			for _, f := range fixtureIDs(r) {
				have := implicitKinds(t, lang, f)
				for _, k := range r.ImplicitCalls {
					if !have[k] {
						t.Errorf("%s trap %s: fixture %s: no implicit call of kind %q in %s.calls.jsonl", lang, r.Kind, f, k, f)
					}
				}
			}
		}
	}
}
