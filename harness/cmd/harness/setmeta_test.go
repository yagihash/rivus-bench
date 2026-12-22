package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/toolver"
)

// A take with -only writes the variant list of the set's _meta.json, the same on a second run, and leaves the file as it is when its
// toolchain is not the one in use or not the base truth's. The glob matches no fixture, so nothing is built.
func TestTakeOnlyMeta(t *testing.T) {
	local, err := toolver.Local("go")
	if err != nil {
		t.Fatal(err)
	}
	for set, listed := range map[string]string{"axes": `"ctx":["local","call"]`, "codegen": `"passthru":["generate-func","generate-method"]`} {
		t.Run(set, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "truth", "go", "_meta.json")
			path := filepath.Join(root, set, "go", "_meta.json")
			write := func(p, s string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			take := func() (string, string) {
				t.Helper()
				code, msg := runArgs(t, "take-truth", "-lang", "go", "-set", set, "-root", root, "-only", "none")
				if code != 0 {
					t.Fatalf("code %d: %s", code, msg)
				}
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return string(b), msg
			}
			if err := os.MkdirAll(filepath.Join(root, "templates", "go", set), 0o755); err != nil {
				t.Fatal(err)
			}
			committed := `{"toolchain":"` + local + `"}`
			write(base, committed)
			write(path, committed)
			first, _ := take()
			if !strings.Contains(first, listed) {
				t.Errorf("the variant list: %s", first)
			}
			if second, _ := take(); second != first {
				t.Errorf("a second run: %s", second)
			}
			for name, c := range map[string]struct{ base, committed string }{
				"another toolchain in use":      {`{"toolchain":"go0"}`, `{"toolchain":"go0"}`},
				"another toolchain of the base": {`{"toolchain":"go0"}`, committed},
			} {
				write(base, c.base)
				write(path, c.committed)
				if got, msg := take(); got != c.committed || !strings.Contains(msg, "left as it is") {
					t.Errorf("%s: %s: %s", name, got, msg)
				}
			}
		})
	}
}
