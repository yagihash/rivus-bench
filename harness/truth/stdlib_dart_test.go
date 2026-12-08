package truth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
)

// stdlibDartRoot is stdlibRoot for Dart: testdata/stdlib/dart/strings.json as templates/dart/stdlib/strings.json (edited by edit), generated.
func stdlibDartRoot(t *testing.T, edit func(string) string) string {
	t.Helper()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	root := t.TempDir()
	put := func(name string, b []byte) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(p string) []byte {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, f := range []string{"lib/rt.dart", "pubspec.yaml"} {
		put("harness/rt/dart/"+f, read("../rt/dart/"+f))
	}
	put("grammar/dart/pubspec.yaml", read("../../grammar/dart/pubspec.yaml"))
	put("templates/dart/stdlib/strings.json", []byte(edit(string(read("testdata/stdlib/dart/strings.json")))))
	if errs := gen.GenerateStdlib(root, "dart"); len(errs) > 0 {
		t.Fatal(errs)
	}
	return root
}

func takeStdlibDart(t *testing.T, root string) (map[string][]byte, error) {
	t.Helper()
	l, err := StdlibLang(DartLang)
	if err != nil {
		t.Fatal(err)
	}
	return TakeStdlib(root, l, TakeOptions{})
}

// The Dart driver takes the carry of each variant from its runs, as the Go one does, and the take is deterministic.
func TestTakeStdlibDart(t *testing.T) {
	root := stdlibDartRoot(t, func(s string) string { return s })
	files, err := takeStdlibDart(t, root)
	if err != nil {
		t.Fatal(err)
	}
	again, err := takeStdlibDart(t, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(files, again); err != nil {
		t.Error(err)
	}
	flow := string(files["strings.flow.jsonl"])
	for _, w := range []string{
		`"id":"dart-stdlib-String.trim@s"`, `"carry":"whole"`, `"verbatim":true`, `"verbatim":false`, `"carry":"part"`, `"carry":"derived"`, `"carry":"none"`,
		`"flow":false`, `"reason":"no-dependence"`, `"std_pkg":"dart:core"`, `"std_kind":"strings"`, `"sink_type":"int"`,
	} {
		if !strings.Contains(flow, w) {
			t.Errorf("flow rows lack %s:\n%s", w, flow)
		}
	}
	if n := strings.Count(flow, "\n"); n != 4 {
		t.Errorf("%d rows, want one per entry (4)", n)
	}
}

// A claim that the Dart runs do not say fails the take.
func TestTakeStdlibDartClaimMismatch(t *testing.T) {
	for name, c := range map[string]struct{ from, to, want string }{
		"whole claimed, part observed":   {`s.trim()`, `s.split('-').first`, "claimed whole, the runs say part"},
		"none claimed, part observed":    {`startsWith('src')`, `startsWith('src1')`, "claimed none, the runs say part"},
		"derived claimed, none observed": {`var n = s.length;`, `var n = s.length * 0;`, "claimed derived, the runs say none"},
	} {
		_, err := takeStdlibDart(t, stdlibDartRoot(t, func(s string) string { return strings.Replace(s, c.from, c.to, 1) }))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}
