package dart

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"
)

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
			Callee   string `json:"callee"`
			File     string `json:"file"`
			Line     int    `json:"line"`
			Col      int    `json:"col"`
			Via      string `json:"via"`
			ViaEntry string `json:"via_entry"`
		} `json:"calls"`
		End   string `json:"end"`
		Marks []int  `json:"marks"`
	} `json:"runs"`
}

var pubGet sync.Once

func run(t *testing.T, args ...string) (string, out) {
	t.Helper()
	// The fixture imports the runtime as package:rivus_bench_rt, which needs .dart_tool/package_config.json (offline: no dependency).
	pubGet.Do(func() {
		if b, err := exec.Command("dart", "pub", "get", "--offline").CombinedOutput(); err != nil {
			t.Fatalf("dart pub get: %v: %s", err, b)
		}
	})
	cmd := exec.Command("dart", append([]string{"run", "testdata/fixture.dart"}, args...)...)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	if err := cmd.Run(); err != nil {
		t.Fatalf("dart run: %v: %s", err, se.String())
	}
	var o out
	if err := json.Unmarshal(so.Bytes(), &o); err != nil {
		t.Fatalf("output: %v: %s", err, so.String())
	}
	return so.String(), o
}

func TestDriver(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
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
	}
	want := []key{
		{"[false,false]", "return", "[1,3,4]"},
		{"[true,false]", "return", "[1,2,4]"},
		{"[true,true]", "throw", "[1,2]"},
		{"[false,true]", "throw", "[1,3]"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
	// Each call has its own end: boom throws, add and the comparator return, also when the run throws.
	var acts []string
	for _, a := range o.Runs[2].Acts {
		acts = append(acts, fmt.Sprintf("%s/%d/%s", a.Callee, a.Entry, a.End))
	}
	wantActs := []string{"fixture.dart:5:5 add/2/return", "fixture.dart:27:10 func-lit/2/return", "fixture.dart:27:10 func-lit/2/return", "fixture.dart:27:10 func-lit/2/return", "fixture.dart:61:6 boom/2/throw"}
	if !reflect.DeepEqual(acts, wantActs) {
		t.Errorf("acts %v, want %v", acts, wantActs)
	}
	cs := o.Runs[0].Calls
	if len(cs) != 2 {
		t.Fatalf("calls %+v", cs)
	}
	// Direct call: the site is the fixture line and column of `add(1)`.
	if c := cs[0]; c.File != "fixture.dart" || c.Line != 25 || c.Col != 3 || c.Via != "" {
		t.Errorf("add: %+v", c)
	}
	// Comparator called by List.sort: the site is the sort call in the fixture.
	if c := cs[1]; c.Line != 27 || c.Col != 5 || c.Via != "std" || c.ViaEntry != "" {
		t.Errorf("cmp: %+v", c)
	}
}

func TestAsyncAndSeq(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	_, o := run(t, "--async")
	if len(o.Runs) != 4 || !reflect.DeepEqual(o.Runs[0].Marks, []int{9, 1, 3, 4}) {
		t.Fatalf("async: %+v", o.Runs)
	}
	if c := o.Runs[0].Calls[0]; c.Callee != "fixture.dart:10:14 later" || c.Line != 40 {
		t.Errorf("later: %+v", c)
	}
	_, o = run(t, "--seq", "1,1")
	if o.Mode != "seq" || len(o.Runs) != 1 || o.Runs[0].End != "throw" || !reflect.DeepEqual(o.Runs[0].Marks, []int{1, 2}) {
		t.Fatalf("seq: %+v", o)
	}
}

func TestLateRecords(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	for _, flag := range []string{"--late", "--late-error"} {
		for _, extra := range [][]string{nil, {"--seq", "0,0"}} {
			cmd := exec.Command("dart", append([]string{"run", "testdata/fixture.dart", flag}, extra...)...)
			var so, se bytes.Buffer
			cmd.Stdout, cmd.Stderr = &so, &se
			if err := cmd.Run(); err == nil {
				t.Errorf("%s %v: want a failure, got %s", flag, extra, so.String())
			} else if !strings.Contains(se.String(), "after their run ended") || so.Len() != 0 {
				t.Errorf("%s %v: stdout %q stderr %q", flag, extra, so.String(), se.String())
			}
		}
	}
}

func TestStrings(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	raw, _ := run(t, "--strings", "--seq", "")
	if !strings.Contains(raw, `"stringSinks":["src-1"]`) || !strings.Contains(raw, `"sinks":[5]`) {
		t.Errorf("seq: %s", raw)
	}
	raw, _ = run(t, "--strings", "--flows", "-1,6")
	if raw != "{\"flows\":{\"s\":[[[5]],[[4]]]},\"strings\":{\"s\":[[[\"src-1\"]],[[\"src6\"]]]}}\n" {
		t.Errorf("flows: %s", raw)
	}
}
