package rust

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// cargo runs `cargo <args>` in this directory with its caches and build output under the
// test's temporary directory (the default ~/.cargo is not readable in the sandbox).
func cargo(t *testing.T, args ...string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("cargo"); err != nil {
		t.Skip("cargo is not on PATH")
	}
	tmp := os.Getenv("TMPDIR")
	if tmp == "" {
		tmp = os.TempDir()
	}
	cmd := exec.Command("cargo", append(args, "--offline", "--quiet")...)
	cmd.Env = append(os.Environ(),
		"CARGO_HOME="+filepath.Join(tmp, "rivus-bench-cargo-home"),
		"CARGO_TARGET_DIR="+filepath.Join(tmp, "rivus-bench-rt-rust-target"))
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err := cmd.Run()
	if err != nil {
		t.Logf("stderr: %s", se.String())
	}
	return so.String(), err
}

// The unit tests of rt.rs (the explorer, the bounds, the isolation check).
func TestCargoTest(t *testing.T) {
	if out, err := cargo(t, "test"); err != nil {
		t.Fatalf("cargo test: %v\n%s", err, out)
	}
}

type out struct {
	Mode string `json:"mode"`
	Runs []struct {
		Answered []bool `json:"answered"`
		End      string `json:"end"`
		Lines    []int  `json:"lines"`
		Marks    []int  `json:"marks"`
	} `json:"runs"`
}

func run(t *testing.T, args ...string) (string, out) {
	t.Helper()
	raw, err := cargo(t, append([]string{"run", "--example", "fixture", "--"}, args...)...)
	if err != nil {
		t.Fatalf("cargo run: %v", err)
	}
	var o out
	if err := json.Unmarshal([]byte(raw), &o); err != nil {
		t.Fatalf("output: %v: %s", err, raw)
	}
	return raw, o
}

// The driver of a fixture: the same walk and the same output shape as the Go and Dart drivers.
func TestDriver(t *testing.T) {
	raw, o := run(t)
	if raw2, _ := run(t); raw != raw2 {
		t.Fatalf("output differs between two runs:\n%s\n%s", raw, raw2)
	}
	if o.Mode != "explore" || len(o.Runs) != 4 {
		t.Fatalf("mode %q, %d runs", o.Mode, len(o.Runs))
	}
	type key struct {
		ans   string
		end   string
		marks string
	}
	var got []key
	for _, r := range o.Runs {
		m, _ := json.Marshal(r.Marks)
		a, _ := json.Marshal(r.Answered)
		got = append(got, key{string(a), r.End, string(m)})
		if len(r.Lines) != len(r.Marks) {
			t.Errorf("lines %v, marks %v", r.Lines, r.Marks)
		}
	}
	want := []key{
		{"[false,false]", "return", "[1,3,4]"},
		{"[true,false]", "return", "[1,2,4]"},
		{"[true,true]", "panic", "[1,2]"},
		{"[false,true]", "panic", "[1,3]"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
	// the t(1) call of examples/fixture.rs
	if l := o.Runs[0].Lines; l[0] != 8 {
		t.Errorf("lines %v", l)
	}
}

func TestSeq(t *testing.T) {
	_, o := run(t, "--seq", "1,1")
	if o.Mode != "seq" || len(o.Runs) != 1 || o.Runs[0].End != "panic" || !reflect.DeepEqual(o.Runs[0].Marks, []int{1, 2}) {
		t.Fatalf("seq: %+v", o)
	}
}
