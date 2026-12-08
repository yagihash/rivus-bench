package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

// copyStdlibTable puts testdata/stdlib/templates/go/stdlib/strings.json (a tiny Go `strings` table) into a fresh root.
func copyStdlibTable(t *testing.T, edit func(string) string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/stdlib/templates/go/stdlib/strings.json")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := filepath.Join(root, "templates", "go", "stdlib")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "strings.json"), []byte(edit(string(b))), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestStdlibGenerateAndCheck(t *testing.T) {
	root := copyStdlibTable(t, func(s string) string { return s })
	if errs := CheckStdlibTree(root, "go"); len(errs) != 2 || !strings.Contains(errs[0], "is not what gen-stdlib generates") {
		t.Fatalf("before generating: %v", errs)
	}
	if errs := GenerateStdlib(root, "go"); len(errs) > 0 {
		t.Fatal(errs)
	}
	if errs := CheckStdlibTree(root, "go"); len(errs) > 0 {
		t.Fatalf("after generating: %v", errs)
	}
	src, err := os.ReadFile(filepath.Join(root, "stdlib", "go", "strings", "fixture.go"))
	if err != nil || !strings.Contains(string(src), "func flow_to_upper()") || !strings.Contains(string(src), `"strings"`) {
		t.Fatalf("fixture.go: %v\n%s", err, src)
	}
	if err := os.WriteFile(filepath.Join(root, "stdlib", "go", "strings", "fixture.go"), append(src, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if errs := CheckStdlibTree(root, "go"); len(errs) != 1 {
		t.Fatalf("a changed fixture: %v", errs)
	}
}

func TestStdlibNoTableWritesNothing(t *testing.T) {
	root := t.TempDir()
	if errs := GenerateStdlib(root, "go"); len(errs) > 0 {
		t.Fatal(errs)
	}
	if _, err := os.Stat(filepath.Join(root, "stdlib")); err == nil {
		t.Fatal("stdlib/ was written with no table")
	}
}

func TestStdlibTableChecks(t *testing.T) {
	for name, c := range map[string]struct{ from, to, want string }{
		"a missing claim":    {`"carry": "none"`, `"carry": "part"`, "no entry claims none"},
		"an unknown carry":   {`"carry": "whole"`, `"carry": "most"`, "carry"},
		"the row names std":  {`"row": "strings.Index@s"`, `"row": "strings.Count@s"`, "std"},
		"an operand in caps": {`"row": "strings.Index@s"`, `"row": "strings.Index@S"`, "std"},
		"a foreign kind":     {`"kind": "strings"`, `"kind": "format"`, "kind"},
	} {
		root := copyStdlibTable(t, func(s string) string { return strings.Replace(s, c.from, c.to, 1) })
		errs := CheckStdlibTree(root, "go")
		if len(errs) == 0 || !strings.Contains(strings.Join(errs, "\n"), c.want) {
			t.Errorf("%s: %v, want a problem with %q", name, errs, c.want)
		}
	}
	if got := table.StdlibID("go", "strings.ReplaceAll@old"); got != "go-stdlib-strings.ReplaceAll@old" {
		t.Errorf("StdlibID = %q", got)
	}
}
