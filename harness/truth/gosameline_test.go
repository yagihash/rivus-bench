package truth

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// The copy the take runs tells the calls of one line apart: the sites the run reports resolve to the call that made each.
func TestGoSharedLine(t *testing.T) {
	const dir = "testdata/samename"
	src, err := os.ReadFile(dir + "/fixture.go")
	if err != nil {
		t.Fatal(err)
	}
	wrapped, _, err := wrap.Go(src)
	if err != nil {
		t.Fatal(err)
	}
	bin, err := goBuildIn("harness/truth/testdata", "../..", "samename", t.TempDir(), wrapped)
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(args ...string) ([]string, error) {
		out, err := exec.Command(bin, args...).Output()
		if err != nil {
			t.Fatal(err)
		}
		var calls []rt.Call
		if err := json.Unmarshal(out, &calls); err != nil {
			t.Fatal(err)
		}
		edges, _ := edgesOf([]rt.Run{{Calls: calls}})
		res, err := Resolve(src, []string{"tostring", "defer"}, edges)
		var got []string
		for _, r := range res {
			got = append(got, fmt.Sprintf("%d:%d %s %s", r.Line, r.Col, r.Callee, r.ViaEntry))
		}
		slices.Sort(got)
		return got, err
	}

	got, err := resolve()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"41:2 two ",
		"41:6 at ",
		"41:15 at ",
		"42:6 at ",
		"42:11 at ",
		"43:6 step ",
		"43:25 step ",
		"45:9 at ",
		"45:18 b.at ",
		"46:9 String fmt.Sprint",
		"46:26 String fmt.Sprintln",
		"47:9 lit ",
		"48:10 at ",
		"48:20 at ",
		"49:7 at ",
		"50:2 load ",
		"51:2 both ",
		"68:2 clean ", // the return, once, for the runs that panic and those that return
		"68:28 pattern ",
		"74:2 clean ",
		"74:28 pattern ",
		"74:65 pattern ",
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// both calls of next start at x: one site cannot name two calls
	if _, err := resolve("chain"); err == nil || !strings.Contains(err.Error(), "two calls of it start at column 2") {
		t.Errorf("chain: got %v", err)
	}
}
