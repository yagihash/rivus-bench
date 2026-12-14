package toolver

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWarn(t *testing.T) {
	p := filepath.Join(t.TempDir(), "_meta.json")
	if err := os.WriteFile(p, []byte(`{"toolchain":"3.14.1 (stable)"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, local, want string }{
		{"another version", "3.14.2 (stable)", "committed truth was taken with \"3.14.1 (stable)\""},
		{"the same version", "3.14.1 (stable)", ""},
	} {
		var b bytes.Buffer
		warn(&b, "dart", p, func(string) (string, error) { return c.local, nil })
		got := b.String()
		if c.want == "" && got != "" || c.want != "" && (!strings.Contains(got, c.want) || !strings.Contains(got, "3.14.2") || !strings.Contains(got, "ci.yml") || !strings.Contains(got, "CI's version")) {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

func TestMetaPath(t *testing.T) {
	for set, want := range map[string]string{"combos": "r/combos/go/_meta.json", "perf": "r/truth/go/_meta.json", "": "r/truth/go/_meta.json"} {
		if got := MetaPath("r", set, "go"); got != filepath.FromSlash(want) {
			t.Errorf("%q: %s", set, got)
		}
	}
}

func TestWarnNoRecord(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(empty, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(dir, "missing.json"), empty} {
		var b bytes.Buffer
		warn(&b, "dart", p, func(string) (string, error) { return "3.14.2 (stable)", nil })
		if b.Len() != 0 {
			t.Errorf("%s: warned %q", p, b.String())
		}
	}
}
