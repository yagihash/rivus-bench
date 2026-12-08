package dart

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

type progRun struct {
	Seq   []bool                     `json:"seq"`
	Sinks []struct{ ID, Val string } `json:"sinks"`
}

func runProg(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	pubGet.Do(func() {
		if b, err := exec.Command("dart", "pub", "get", "--offline").CombinedOutput(); err != nil {
			t.Fatalf("dart pub get: %v: %s", err, b)
		}
	})
	cmd := exec.Command("dart", append([]string{"run", "testdata/prog_fixture.dart"}, args...)...)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err = cmd.Run()
	return so.String(), se.String(), err
}

func sinks(r progRun) (out []string) {
	for _, s := range r.Sinks {
		out = append(out, s.ID+"="+s.Val)
	}
	return
}

func TestProgPass(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	so, se, err := runProg(t, "--flows", "-1,6")
	if err != nil {
		t.Fatalf("%v: %s", err, se)
	}
	var o struct {
		Flows map[string]map[string][][]progRun `json:"flows"`
		Calls map[string][]struct {
			Callee, File string
			Line, Col    int
		} `json:"calls"`
	}
	if err := json.Unmarshal([]byte(so), &o); err != nil {
		t.Fatal(err, so)
	}
	// source a takes the pass value: s1 has one decision (d(), asked only when a > 0), so a = -1 has one run and a = 6 two
	a := o.Flows["s1"]["a"]
	if len(a) != 2 || len(a[0]) != 1 || len(a[1]) != 2 {
		t.Fatalf("a: %+v", a)
	}
	if got := sinks(a[0][0]); !reflect.DeepEqual(got, []string{"k2=40", "s=src-1"}) { // b is its own constant, 10*(1+1)
		t.Errorf("a=-1: %v", got)
	}
	if got := sinks(a[1][1]); !reflect.DeepEqual(got, []string{"k=1", "k2=40", "s=src6"}) || !reflect.DeepEqual(a[1][1].Seq, []bool{true}) {
		t.Errorf("a=6, d() true: %v %v", got, a[1][1].Seq)
	}
	// source b takes the value, a is its own constant 10: the trace of k2 changes with b, and twice() is the one call, made from s1
	b := o.Flows["s1"]["b"]
	if got := sinks(b[1][0]); !reflect.DeepEqual(got, []string{"k2=12", "s=src10"}) {
		t.Errorf("b=6: %v", got)
	}
	if cs := o.Calls["s1"]; len(cs) != 1 || cs[0].Callee != "prog_fixture.dart:4:5 twice" || cs[0].File != "prog_fixture.dart" || cs[0].Line != 14 {
		t.Errorf("calls: %+v", cs)
	}
	if len(o.Flows["s2"]["a"][0]) != 1 {
		t.Errorf("s2: %+v", o.Flows["s2"])
	}
	if _, se, err := runProg(t); err == nil || se == "" {
		t.Errorf("no --flows: want an error, got %v %q", err, se)
	}
	// no files: the message on stderr and exit status 1, not an unhandled exception
	_, se, err = runProg(t, "--flows", "1", "--no-files")
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 || !strings.Contains(se, "files must list") {
		t.Errorf("--no-files: want exit 1 and a message, got %v %q", err, se)
	}
}
