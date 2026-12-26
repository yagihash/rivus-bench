package ptake

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yagihash/rivus-bench/harness/rt/go/prog"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// part is what a driver writes for the scenarios.
func part(scenarios ...string) string {
	var flows, calls, called []string
	for _, s := range scenarios {
		flows = append(flows, fmt.Sprintf(`%q:{"a":[[{"seq":[],"sinks":[{"id":"k","val":%q}]}]]}`, s, s))
		calls = append(calls, fmt.Sprintf(`%q:[{"Callee":%q}]`, s, s))
		called = append(called, fmt.Sprintf(`%q:["a"]`, s))
	}
	return `{"flows":{` + strings.Join(flows, ",") + `},"calls":{` + strings.Join(calls, ",") + `},"called":{` + strings.Join(called, ",") + `}}`
}

// fake is a driver that writes out(scenario), and fails when that is empty.
func fake(out func(scenario string) string) func(context.Context, string, string) *exec.Cmd {
	return func(ctx context.Context, _, scenario string) *exec.Cmd {
		if o := out(scenario); o != "" {
			return exec.CommandContext(ctx, "printf", "%s", o)
		}
		return exec.CommandContext(ctx, "sh", "-c", "echo boom >&2; exit 1")
	}
}

func TestRunDriverJoin(t *testing.T) {
	for _, c := range []struct {
		name string
		out  func(string) string
		want []string // in the error
	}{
		{"missing", func(s string) string {
			if s == "s2" {
				return part()
			}
			return part(s)
		}, []string{"s2 is not in the result"}},
		{"doubled", func(string) string { return part("s1") }, []string{"s1 is in the result twice"}},
		{"uncalled", func(s string) string {
			if s == "s2" {
				return strings.Replace(part(s), `,"called":{"s2":["a"]}`, "", 1)
			}
			return part(s)
		}, []string{`flows of the scenario "s2" without the sources it called`}},
		{"unknown", func(s string) string { return part(s, "other") }, []string{`"other", which the program does not have`}},
		{"failing", func(s string) string {
			if s == "s2" {
				return ""
			}
			return part(s)
		}, []string{"scenario s2:", "boom"}},
	} {
		_, err := RunDriver(time.Minute, []int{1}, []string{"s1", "s2", "s3"}, fake(c.out))
		for _, w := range c.want {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("%s: want %q in the error, got %v", c.name, w, err)
			}
		}
	}
}

func TestRunDriverWorkers(t *testing.T) {
	old := truth.JobsFlag
	defer func() { truth.JobsFlag = old }()
	var scenarios []string
	for i := range 9 {
		scenarios = append(scenarios, fmt.Sprintf("s%d", i))
	}
	var got []string
	for _, n := range []int{1, 4} {
		truth.JobsFlag = n
		o, err := RunDriver(time.Minute, []int{1}, scenarios, fake(func(s string) string { return part(s) }))
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(o)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, string(b))
	}
	var want prog.Obs
	if err := json.Unmarshal([]byte(part(scenarios...)), &want); err != nil {
		t.Fatal(err)
	}
	w, _ := json.Marshal(want)
	if got[0] != string(w) || got[1] != string(w) {
		t.Errorf("one worker %s\nfour workers %s\nwant %s", got[0], got[1], w)
	}
}

func TestWorkersLocalCap(t *testing.T) {
	old := truth.JobsFlag
	defer func() { truth.JobsFlag = old }()
	truth.JobsFlag = 100
	for ci, want := range map[string]int{"": truth.LocalMaxJobs, "true": 100} {
		t.Setenv("CI", ci)
		if n := workers(); n != want {
			t.Errorf("CI=%q: %d processes at once, want %d", ci, n, want)
		}
	}
}

// The first scenario that fails or times out ends the pass: the hanging processes are killed, no other one starts, and the error names
// that scenario and not a killed one.
func TestRunDriverStopsAtFirstFailure(t *testing.T) {
	old := truth.JobsFlag
	defer func() { truth.JobsFlag = old }()
	truth.JobsFlag = 2
	for _, c := range []struct {
		name    string
		timeout time.Duration
		fail    string // the scenario that fails at once; the others hang
		want    string
	}{
		{"failure", time.Minute, "s1", "scenario s1:"},
		{"timeout", 500 * time.Millisecond, "", "scenario s"},
	} {
		var started atomic.Int32
		begin := time.Now()
		_, err := RunDriver(c.timeout, []int{1}, []string{"s0", "s1", "s2", "s3", "s4", "s5"}, func(ctx context.Context, _, scenario string) *exec.Cmd {
			started.Add(1)
			if scenario == c.fail {
				return exec.CommandContext(ctx, "false")
			}
			return exec.CommandContext(ctx, "sleep", "30")
		})
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Count(err.Error(), "scenario ") != 1 {
			t.Errorf("%s: want one scenario, %q, in the error, got %v", c.name, c.want, err)
		}
		if d := time.Since(begin); d > 10*time.Second {
			t.Errorf("%s: the pass took %v", c.name, d)
		}
		if n := started.Load(); n > 2 {
			t.Errorf("%s: %d processes started, want those of the two workers only", c.name, n)
		}
	}
}
