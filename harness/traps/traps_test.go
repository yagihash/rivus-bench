// Package traps checks the source: trap rows of templates/<lang>/rows against the committed fixtures and truth.
//
// A trap row names the fixtures that show it and a regexp (grep); the test greps each fixture's
// own code for the regexp. It also checks the expected kinds against the calls truth: every kind
// expected of a fixture (its fixture_implicit entry, else the row's implicit_calls) is an implicit
// call (implicit: true) of that kind in the committed truth/<lang>/<fixture>.calls.jsonl, so the
// trap shows in what the run saw, not only in the source. Both checks run for every language.
package traps

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

var (
	importLine  = regexp.MustCompile(`(?m)^(?:import|use) .*$`)
	lineComment = regexp.MustCompile(`(?m)//.*$`)
)

// code returns the fixture's own code: no comments (the committed fixtures have no wrapper).
func code(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := importLine.ReplaceAllString(string(b), "")
	s = lineComment.ReplaceAllString(s, "")
	return s
}

const root = "../.."

var langs = []string{"dart", "go", "rust"}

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

// fixtureFile is the source file name in a fixture directory.
var fixtureFile = map[string]string{"go": "fixture.go", "dart": "fixture.dart", "rust": "fixture.rs"}

// TestTrapsPresent: for every language with trap rows, every trap row that points at fixtures
// names fixtures that exist and whose own code matches the row's grep.
func TestTrapsPresent(t *testing.T) {
	for _, lang := range langs {
		testPresent(t, lang)
	}
}

func testPresent(t *testing.T, lang string) {
	traps := trapRows(t, lang)
	if len(traps) == 0 && lang == "rust" {
		return // the Rust trap rows (std macros) come with stage 7
	}
	if len(traps) == 0 {
		t.Fatalf("no trap rows in templates/%s/rows", lang)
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
			path := filepath.Join(root, "fixtures", lang, f, fixtureFile[lang])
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

// expected is what fixture f of the row has to show: its own entry in fixture_implicit, else the row's implicit_calls.
func expected(r table.Row, f string) []string {
	if !r.Pointer() {
		return r.ImplicitCalls
	}
	return r.Expected(f)
}

// TestTrapsImplicitCalls: the implicit calls a trap row expects of a fixture are in its calls truth.
func TestTrapsImplicitCalls(t *testing.T) {
	for _, lang := range langs {
		for _, r := range trapRows(t, lang) {
			for _, f := range fixtureIDs(r) {
				have := implicitKinds(t, lang, f)
				for _, k := range expected(r, f) {
					if !have[k] {
						t.Errorf("%s trap %s: fixture %s: no implicit call of kind %q in %s.calls.jsonl", lang, r.Kind, f, k, f)
					}
				}
			}
		}
	}
}
