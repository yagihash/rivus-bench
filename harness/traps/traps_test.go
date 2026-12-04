// Package traps checks docs/DART-TRAPS.md against the committed Dart fixtures.
//
// Every trap of the spec has a regexp here; the test greps the fixtures' own code for it
// (the probe wrapper that harness generate adds, with its try / catch / rethrow / finally,
// is cut off first) and requires that docs/DART-TRAPS.md names, for the trap, at least one
// fixture that matches and the row (the fixture directory's kind) it belongs to.
package traps

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
)

type trap struct {
	id string
	re string
}

// The regexps are matched against the fixture code with comments removed. (?s) lets . cross lines.
var traps = []trap{
	{"cascade", `[^.]\.\.[^.?]`},
	{"null-aware-cascade", `\?\.\.`},
	{"null-aware-member", `\?\.[A-Za-z_]`},
	{"if-null", `\?\?[^=]`},
	{"null-aware-assign", `\?\?=`},
	{"null-assert", `[\w)\]]![^=]`},
	{"collection-if", `[\[,]\s*if\s*\(|[=(]\s*\{\s*if\s*\(`},
	{"collection-for", `[\[,]\s*(await\s+)?for\s*\(|[=(]\s*\{\s*(await\s+)?for\s*\(`},
	{"null-aware-spread", `\.\.\.\?`},
	{"pattern", `\bcase\s+(final|var|[A-Z]\w*\(|[\[({])|\b(final|var)\s*[\[({][^)\]}]*[)\]}]\s*=[^=]`},
	{"record", `\(\s*\w+:\s*[^()]*\)|\(\s*[^(),]+,\s*[^()]*\)\s*(\w+\s*=|=>|\{)|=\s*\(\s*\w+:|\.\$[0-9]`},
	{"late", `\blate\b`},
	{"getter", `\bget\s+\w+\s*(=>|\{)`},
	{"setter", `\bset\s+\w+\s*\(`},
	{"operator", `\boperator\s*\S+\s*\(`},
	{"call-method", `[\w>?]\s+call\s*\([^()]*\)\s*(=>|\{|async)`},
	{"interpolation", `['"][^'"\n]*\$(\{|[A-Za-z_])`},
	{"factory", `\bfactory\s+\w+`},
	{"redirecting-factory", `\bfactory\s+[^;{]*=\s*[A-Za-z_]`},
	{"initializer-list", `\)\s*:\s*(this\.)?\w+\s*=[^=]|\)\s*:\s*(assert|super|this)\s*\(`},
	{"super-parameter", `\bsuper\.\w+`},
	{"mixin", `\bmixin\s+\w+`},
	{"extension-method", `\bextension\s+(\w+\s+)?on\b`},
	{"extension-type", `\bextension\s+type\b`},
	{"await", `\bawait\b`},
	{"async-star", `\basync\*`},
	{"sync-star", `\bsync\*`},
	{"await-for", `\bawait\s+for\s*\(`},
	{"return-in-finally", `(?s)\bfinally\s*\{[^}]*?\breturn\b`},
	{"rethrow", `\brethrow\b`},
	{"labeled-continue-in-switch", `(?s)\bswitch\b.*\bcontinue\s+\w+\s*;`},
	{"assert", `\bassert\s*\(`},
}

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

// matching returns the fixture directories whose fixture.dart matches re.
func matching(t *testing.T, re *regexp.Regexp) []string {
	dirs, err := os.ReadDir(fixtures)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, d := range dirs {
		path := filepath.Join(fixtures, d.Name(), "fixture.dart")
		if _, err := os.Stat(path); err != nil {
			continue
		}
		if re.MatchString(code(t, path)) {
			out = append(out, d.Name())
		}
	}
	return out
}

// docLines reads docs/DART-TRAPS.md: "| id | rows | fixtures |" per trap.
func docLines(t *testing.T) map[string][3]string {
	b, err := os.ReadFile("../../docs/DART-TRAPS.md")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][3]string{}
	for _, l := range strings.Split(string(b), "\n") {
		c := strings.Split(strings.Trim(strings.TrimSpace(l), "|"), "|")
		if len(c) != 4 || !strings.HasPrefix(strings.TrimSpace(c[1]), "`") {
			continue
		}
		out[strings.Trim(strings.TrimSpace(c[0]), "`")] = [3]string{c[1], c[2], c[3]}
	}
	return out
}

func TestTrapsListedAndPresent(t *testing.T) {
	doc := docLines(t)
	seen := map[string]bool{}
	for _, tr := range traps {
		seen[tr.id] = true
		re := regexp.MustCompile(tr.re)
		have := matching(t, re)
		if len(have) == 0 {
			t.Errorf("trap %s: no fixture matches %s", tr.id, tr.re)
			continue
		}
		line, ok := doc[tr.id]
		if !ok {
			t.Errorf("trap %s: not listed in docs/DART-TRAPS.md; fixtures that match: %v", tr.id, have)
			continue
		}
		rows := strings.Fields(strings.NewReplacer("`", " ", ",", " ").Replace(line[1]))
		fx := strings.Fields(strings.NewReplacer("`", " ", ",", " ").Replace(line[2]))
		if len(fx) == 0 || len(rows) == 0 {
			t.Errorf("trap %s: the doc line names no row or no fixture", tr.id)
		}
		for _, f := range fx {
			i := sort.SearchStrings(have, f)
			if i == len(have) || have[i] != f {
				t.Errorf("trap %s: fixture %s does not contain the trap's syntax %s", tr.id, f, tr.re)
			}
			kind, _, _ := strings.Cut(f, "--")
			found := false
			for _, r := range rows {
				found = found || strings.ToLower(r) == kind
			}
			if !found {
				t.Errorf("trap %s: fixture %s is not of any listed row %v", tr.id, f, rows)
			}
		}
	}
	for id := range doc {
		if !seen[id] {
			t.Errorf("docs/DART-TRAPS.md lists %s, which the test does not know", id)
		}
	}
}
