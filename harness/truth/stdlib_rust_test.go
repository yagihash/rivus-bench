package truth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
)

// stdlibRustRoot is stdlibRoot for Rust: testdata/stdlib/rust/strings.json as templates/rust/stdlib/strings.json (edited by edit), generated.
func stdlibRustRoot(t *testing.T, edit func(string) string) string {
	t.Helper()
	needCargo(t)
	root := t.TempDir()
	abs, err := filepath.Abs("../rt/rust")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "harness", "rt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(abs, filepath.Join(root, "harness", "rt", "rust")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("testdata/stdlib/rust/strings.json")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, "templates", "rust", "stdlib", "strings.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(edit(string(b))), 0o644); err != nil {
		t.Fatal(err)
	}
	if errs := gen.GenerateStdlib(root, "rust"); len(errs) > 0 {
		t.Fatal(errs)
	}
	return root
}

func takeStdlibRust(t *testing.T, root string) (map[string][]byte, error) {
	t.Helper()
	l, err := StdlibLang(RustLang)
	if err != nil {
		t.Fatal(err)
	}
	return TakeStdlib(root, l, TakeOptions{})
}

// The Rust driver takes the carry of each variant from its runs, as the Go and Dart ones do, and the take is deterministic.
func TestTakeStdlibRust(t *testing.T) {
	root := stdlibRustRoot(t, func(s string) string { return s })
	files, err := takeStdlibRust(t, root)
	if err != nil {
		t.Fatal(err)
	}
	again, err := takeStdlibRust(t, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(files, again); err != nil {
		t.Error(err)
	}
	flow := string(files["strings.flow.jsonl"])
	for _, w := range []string{
		`"id":"rust-stdlib-str::trim@s"`, `"carry":"whole"`, `"verbatim":true`, `"verbatim":false`, `"carry":"part"`, `"carry":"derived"`, `"carry":"none"`,
		`"flow":false`, `"reason":"no-dependence"`, `"std_pkg":"std::str"`, `"std_kind":"strings"`, `"sink_type":"int"`,
	} {
		if !strings.Contains(flow, w) {
			t.Errorf("flow rows lack %s:\n%s", w, flow)
		}
	}
	if n := strings.Count(flow, "\n"); n != 4 {
		t.Errorf("%d rows, want one per entry (4)", n)
	}
}

// A claim that the Rust runs do not say fails the take.
func TestTakeStdlibRustClaimMismatch(t *testing.T) {
	for name, c := range map[string]struct{ from, to, want string }{
		"whole claimed, part observed":   {`let r = s.trim();`, `let r = &s[..4];`, "claimed whole, the runs say part"},
		"none claimed, part observed":    {`starts_with(\"src\");`, `starts_with(\"src1\");`, "claimed none, the runs say part"},
		"derived claimed, none observed": {`s.len() as i64`, `s.len() as i64 * 0`, "claimed derived, the runs say none"},
	} {
		_, err := takeStdlibRust(t, stdlibRustRoot(t, func(s string) string { return strings.Replace(s, c.from, c.to, 1) }))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}
