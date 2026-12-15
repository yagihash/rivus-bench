package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gen-codegen writes nothing while there is no table, refuses a language it does not know, and writes the fixtures of a table, again the same.
func TestGenCodegen(t *testing.T) {
	root := t.TempDir()
	if code, msg := runArgs(t, "gen-codegen", "-lang", "go", "-root", root); code != 0 {
		t.Fatalf("no table: code %d: %s", code, msg)
	}
	if _, err := os.Stat(filepath.Join(root, "codegen")); err == nil {
		t.Error("codegen/ was made with no table")
	}
	if code, _ := runArgs(t, "gen-codegen", "-lang", "perl", "-root", root); code != 2 {
		t.Errorf("an unknown language: code %d", code)
	}
	dir := filepath.Join(root, "templates", "go", "codegen")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	table := `{"shape":"passthru","variants":[{"name":"generate-func","flow":["x := {SRC}","{SINK}(x)"],"ctrl":["x := {SRC}","{SINK}({K})"],
 "gen":[{"name":"fixture_gen.go","head":["package main"]}],"mark":"package"},{"name":"generate-method","n_a":"r"}]}`
	if err := os.WriteFile(filepath.Join(dir, "passthru.json"), []byte(table), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if code, msg := runArgs(t, "gen-codegen", "-lang", "go", "-root", root); code != 0 {
			t.Fatalf("pass %d: code %d: %s", i, code, msg)
		}
	}
	b, err := os.ReadFile(filepath.Join(root, "codegen", "go", "fixtures", "passthru--generate-func", "fixture.go"))
	if err != nil || !strings.Contains(string(b), "func ctrl_string()") {
		t.Errorf("fixture.go: %v\n%s", err, b)
	}
}

// take-truth -set codegen does nothing while there is no codegen/<lang>, check-grammar -set codegen passes on no tree, and a flag that the
// set does not take is refused.
func TestCodegenSetNoTree(t *testing.T) {
	root := t.TempDir()
	for _, cmd := range []string{"take-truth", "check-grammar"} {
		if code, msg := runArgs(t, cmd, "-lang", "go", "-set", "codegen", "-root", root); code != 0 {
			t.Fatalf("%s: code %d: %s", cmd, code, msg)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "codegen")); err == nil {
		t.Error("codegen/ was made")
	}
	if code, msg := runArgs(t, "take-truth", "-lang", "go", "-set", "codegen", "-root", root, "-verify-inputs"); code != 2 || !strings.Contains(msg, "-set codegen") {
		t.Errorf("a flag the set does not take: code %d: %s", code, msg)
	}
	if code, _ := runArgs(t, "take-truth", "-lang", "perl", "-set", "codegen", "-root", root); code != 2 {
		t.Errorf("an unknown language: code %d", code)
	}
}
