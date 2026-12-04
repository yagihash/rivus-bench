// Package traps checks the source: trap rows of templates/dart/rows against the committed fixtures.
//
// A trap row names the fixtures that show it and a regexp (grep); the test greps each fixture's
// own code for the regexp (the probe wrapper that harness generate adds, with its try / catch /
// rethrow / finally, is cut off first).
package traps

import (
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

const fixtures = "../../fixtures/dart"

// dartTraps are the source: trap rows of templates/dart/rows.
func dartTraps(t *testing.T) []table.Row {
	rows, err := table.LoadDir("../../templates/dart/rows")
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

// TestTrapsPresent: every trap row that points at fixtures names fixtures that exist and whose
// own code matches the row's grep.
func TestTrapsPresent(t *testing.T) {
	traps := dartTraps(t)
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
			path := filepath.Join(fixtures, f, "fixture.dart")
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
