package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// runArgs runs the command with files for its output and returns its exit code and what it wrote to stderr.
func runArgs(t *testing.T, args ...string) (int, string) {
	t.Helper()
	out, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	errf, err := os.CreateTemp(t.TempDir(), "err")
	if err != nil {
		t.Fatal(err)
	}
	code := run(args, out, errf)
	b, _ := os.ReadFile(errf.Name())
	return code, string(b)
}

// TestTakeTruthFlags: the flags of the input index are for Rust only, and -verify-inputs takes no other selection.
func TestTakeTruthFlags(t *testing.T) {
	for _, args := range [][]string{
		{"take-truth", "-lang", "go", "-verify-inputs"},
		{"take-truth", "-lang", "dart", "-skip-unchanged"},
		{"take-truth", "-lang", "rust", "-verify-inputs", "-only", "assert"},
		{"take-truth", "-lang", "rust", "-verify-inputs", "-skip-unchanged"},
		{"take-truth", "-lang", "rust", "-verify-inputs", "-timings", "-"},
		{"take-truth", "-lang", "rust", "-only", ","},
	} {
		if code, msg := runArgs(t, args...); code != 2 || !strings.Contains(msg, "take-truth:") {
			t.Errorf("%v: code %d, %q", args, code, msg)
		}
	}
}

// TestOnlyIsForTakeTruth: the other subcommands reject -only instead of ignoring it.
func TestOnlyIsForTakeTruth(t *testing.T) {
	for _, args := range [][]string{
		{"generate", "-lang", "go", "-only", "x"},
		{"check-grammar", "-lang", "go", "-only", "x"},
		{"coverage", "-o", t.TempDir(), "-only", "x"},
	} {
		if code, msg := runArgs(t, args...); code != 2 || !strings.Contains(msg, "-only is for take-truth only") {
			t.Errorf("%v: code %d, %q", args, code, msg)
		}
	}
}

// verifyRoot returns a tree for take-truth -lang rust -verify-inputs: links to the committed tree, except truth/, a copy of
// truth/rust whose _inputs.json is changed by edit (nil: left as it is). The committed truth/ is never written.
func verifyRoot(t *testing.T, edit func(string) string) string {
	t.Helper()
	repo, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	ents, err := os.ReadDir(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if e.Name() != "truth" && e.Name() != ".git" {
			if err := os.Symlink(filepath.Join(repo, e.Name()), filepath.Join(root, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	dir := filepath.Join(root, "truth", "rust")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(repo, "truth", "rust", "_inputs.json"))
	if err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		b = []byte(edit(string(b)))
	}
	if err := os.WriteFile(filepath.Join(dir, "_inputs.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// TestVerifyInputsExit: -verify-inputs exits 0 on an index that agrees with the files and 1 on one that does not; it builds nothing.
func TestVerifyInputsExit(t *testing.T) {
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("no rustc: the index records its version")
	}
	if code, msg := runArgs(t, "take-truth", "-lang", "rust", "-verify-inputs", "-root", verifyRoot(t, nil)); code != 0 {
		t.Fatalf("committed index: code %d, %q", code, msg)
	}
	// A fixture whose hash differs from its files'.
	root := verifyRoot(t, func(s string) string {
		return editInputs(t, s, func(fx map[string]string, _ *string) { fx[hostFixture(t, fx)] = "0" })
	})
	code, msg := runArgs(t, "take-truth", "-lang", "rust", "-verify-inputs", "-root", root)
	if code != 1 || !strings.Contains(msg, "its inputs changed") || !strings.Contains(msg, "1 problem(s)") {
		t.Errorf("mismatch: code %d, %q", code, msg)
	}
	// A changed shared hash makes every fixture of this machine stale.
	root = verifyRoot(t, func(s string) string {
		return editInputs(t, s, func(_ map[string]string, shared *string) { *shared = "0" })
	})
	code, msg = runArgs(t, "take-truth", "-lang", "rust", "-verify-inputs", "-root", root)
	if code != 1 || !strings.Contains(msg, "shared inputs") {
		t.Errorf("shared mismatch: code %d, %q", code, msg)
	}
}

// editInputs decodes _inputs.json, lets edit change the fixture hashes and the shared one, and encodes it again.
func editInputs(t *testing.T, s string, edit func(fixtures map[string]string, shared *string)) string {
	t.Helper()
	var v struct {
		Schema   int               `json:"schema"`
		Shared   string            `json:"shared"`
		Fixtures map[string]string `json:"fixtures"`
	}
	if err := json.Unmarshal([]byte(s), &v); err != nil || len(v.Fixtures) == 0 || v.Shared == "" {
		t.Fatalf("_inputs.json: %v, %d fixtures, shared %q", err, len(v.Fixtures), v.Shared)
	}
	edit(v.Fixtures, &v.Shared)
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// hostFixture is a fixture of the index that this machine runs (a row with an `arch` of another machine is not compared).
func hostFixture(t *testing.T, fixtures map[string]string) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := table.LoadDir(filepath.Join(root, "templates", "rust", "rows"))
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range rows {
		if _, ok := fixtures[gen.ID(r)]; ok && r.Generated() && !r.Pointer() && r.OnHost() {
			ids = append(ids, gen.ID(r))
		}
	}
	if len(ids) == 0 {
		t.Fatal("no host fixture in the index")
	}
	sort.Strings(ids)
	return ids[0]
}
