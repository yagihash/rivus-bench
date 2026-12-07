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
