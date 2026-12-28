package truth

import (
	"os"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// TestCheckDriverCalls: a call without a file is the driver's only when its callee is the function the driver runs.
func TestCheckDriverCalls(t *testing.T) {
	for _, c := range []struct {
		name string
		call rt.Call
		ok   bool
	}{
		{"the driver's call", rt.Call{Callee: "fixture.go:9:6 flow_int"}, true},
		{"a call of the fixture", rt.Call{File: "fixture.go", Line: 4, Callee: "fixture.go:2:6 f"}, true},
		{"a func init", rt.Call{Callee: "fixture.go:2:6 init", Init: true}, true},
		{"std's own goroutine", rt.Call{Callee: "fixture.go:2:6 late"}, false},
		{"a callee whose name starts like the driver's", rt.Call{Callee: "fixture.go:2:6 flow_int2"}, false},
	} {
		err := CheckDriverCalls("flow_int", []rt.Call{c.call})
		if c.ok != (err == nil) {
			t.Errorf("%s: %v", c.name, err)
		}
		if err != nil && (!strings.Contains(err.Error(), c.call.Callee) || !strings.Contains(err.Error(), "goroutine of its own")) {
			t.Errorf("%s: the error does not name the callee and the cause: %v", c.name, err)
		}
	}
}

// TestStdGoroutineCall: the two ways the Go takes run a driver fail on a fixture that hands a function to time.AfterFunc.
func TestStdGoroutineCall(t *testing.T) {
	src, err := os.ReadFile("testdata/stdgoroutine/fixture.go")
	if err != nil {
		t.Fatal(err)
	}
	wrapped, _, err := wrap.Go(src)
	if err != nil {
		t.Fatal(err)
	}
	bin, err := goBuildIn("harness/truth/testdata", "../..", "stdgoroutine", t.TempDir(), wrapped)
	if err != nil {
		t.Fatal(err)
	}
	_, runErr := GoLang.Run(bin, "run", false)
	_, _, _, flowErr := GoLang.FlowCalls(bin, []int{1})
	for name, err := range map[string]error{"Run": runErr, "FlowCalls": flowErr} {
		if err == nil || !strings.Contains(err.Error(), "fixture.go:13:6 late") || !strings.Contains(err.Error(), "goroutine of its own") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
