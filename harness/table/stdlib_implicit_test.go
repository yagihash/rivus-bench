package table

import (
	"os"
	"path/filepath"
	"testing"
)

// A table that cannot be read gives an error, and nothing is removed from the working directory (StdImplicitCalls once removed "." on an error).
func TestStdImplicitCallsErrorKeepsWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("sentinel", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"bad.json": `[{"row": `, "kinds.json": `[{"row": "a", "implicit_calls": "std-callback"}]`} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := StdImplicitCalls(p, nil); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := os.Stat("sentinel"); err != nil {
		t.Errorf("the working directory was emptied: %v", err)
	}
}
