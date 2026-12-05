package rust

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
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
		Acts []struct {
			Callee string `json:"callee"`
			Entry  int    `json:"entry"`
			End    string `json:"end"`
		} `json:"acts"`
		Answered []bool `json:"answered"`
		Calls    []struct {
			Callee string `json:"callee"`
			File   string `json:"file"`
			Line   int    `json:"line"`
			Col    int    `json:"col"`
			Via    string `json:"via"`
		} `json:"calls"`
		End   string `json:"end"`
		Lines []int  `json:"lines"`
		Marks []int  `json:"marks"`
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
	if l := o.Runs[0].Lines; l[0] != 15 {
		t.Errorf("lines %v", l)
	}
	// The probes: the entry is called by the driver (no site), add by the fixture, and the
	// comparator by sort_by (the site is the sort_by call, via std).
	cs := o.Runs[0].Calls
	if len(cs) != 3 {
		t.Fatalf("calls %+v", cs)
	}
	if c := cs[0]; c.File != "" || c.Line != 0 || c.Via != "" {
		t.Errorf("entry: %+v", c)
	}
	if c := cs[1]; c.File != "fixture.rs" || c.Line != 21 || c.Col != 5 || c.Via != "" {
		t.Errorf("add: %+v", c)
	}
	if c := cs[2]; c.Line != 23 || c.Col != 7 || c.Via != "std" {
		t.Errorf("closure: %+v", c)
	}
	// Each activation has its own end: the entry panics in the third run, the others return.
	if a := o.Runs[2].Acts; len(a) != 3 || a[0].End != "panic" || a[1].End != "return" || a[2].End != "return" {
		t.Errorf("acts %+v", a)
	}
}

func TestSeq(t *testing.T) {
	_, o := run(t, "--seq", "1,1")
	if o.Mode != "seq" || len(o.Runs) != 1 || o.Runs[0].End != "panic" || !reflect.DeepEqual(o.Runs[0].Marks, []int{1, 2}) {
		t.Fatalf("seq: %+v", o)
	}
}

// `--flows` runs the variants once per source value and prints the sink traces, one list
// per run (the decision sequences in order).
func TestFlows(t *testing.T) {
	raw, err := cargo(t, "run", "--example", "fixture", "--", "--flows", "-1,6,-37")
	if err != nil {
		t.Fatalf("cargo run: %v", err)
	}
	const want = `{"flows":{"flow_if":[[[10],[20]],[[10],[4]],[[10],[16]]]}}`
	if got := strings.TrimSpace(raw); got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}
