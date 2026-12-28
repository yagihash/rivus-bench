package dart

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// A function that std runs from the event loop has no site: the run fails and names it, in every mode of the driver. Every other call
// passes.
func TestCallFromEventLoop(t *testing.T) {
	testtool.Need(t, "dart")
	run(t, "--seq", "") // for its `dart pub get`
	const lost = "no fixture frame below loop_fixture.dart:5:5 work, and the driver did not call it: std ran it from the event loop"
	for kind, fails := range map[string]bool{
		"timer": true, "timer-after-run": true, "when-complete": true, "listen": true,
		"direct": false, "std-callback": false, "lazy-init": false, "await-std": false, "async": false, "timer-closure": false,
	} {
		modes := [][]string{nil, {"--seq", ""}, {"--flows", "6", "--flow-calls"}}
		if kind == "lazy-init" { // set once per process
			modes = [][]string{{"--seq", ""}}
		}
		for _, mode := range modes {
			cmd := exec.Command("dart", append([]string{"run", "testdata/loop_fixture.dart", kind}, mode...)...)
			var so, se bytes.Buffer
			cmd.Stdout, cmd.Stderr = &so, &se
			err := cmd.Run()
			switch {
			case fails && (err == nil || so.Len() != 0 || !strings.Contains(se.String(), lost)):
				t.Errorf("%s %v: want the call to fail the run, got %v, stdout %q, stderr %q", kind, mode, err, so.String(), se.String())
			case !fails && err != nil:
				t.Errorf("%s %v: %v: %s", kind, mode, err, se.String())
			}
		}
	}
	// "--from-loop" lets the functions it names, and no other, be run from the event loop
	for names, fails := range map[string]bool{"loop_fixture.dart:5:5 work": false, "loop_fixture.dart:1:1 other": true} {
		cmd := exec.Command("dart", "run", "testdata/loop_fixture.dart", "listen", "--seq", "", "--from-loop", names)
		if out, err := cmd.CombinedOutput(); (err != nil) != fails {
			t.Errorf("--from-loop %q: %v: %s", names, err, out)
		}
	}
}
