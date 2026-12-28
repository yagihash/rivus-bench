package axes

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// depProgram plays a fixture of the axis dep: functions of the fixture that the dependency calls, one that std calls between the
// dependency and the fixture, and an explicit call. It prints the calls its probes saw.
const depProgram = `package main

import (
	"encoding/json"
	"os"
	"sort"

	"example.invalid/rbcalldep/flight"
	"example.invalid/rbcalldep/lane"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func direct() { defer rt.P("fixture.go:14:6 direct")() }

type box struct{ n int }

func (b *box) load() int { defer rt.P("fixture.go:1:1 load")(); return b.n }

func run() {
	b := &box{}
	lane.RunInt(b.load)
	var g flight.Group
	g.Do("k", func() (any, error) { defer rt.P("fixture.go:18:14 func1")(); return nil, nil })
	lane.RunInt(func() int { defer rt.P("fixture.go:19:14 func2")(); return 1 })
	lane.RunString(func() string {
		defer rt.P("fixture.go:20:17 func3")()
		direct()
		return ""
	})
	lane.RunInt(func() int {
		sort.Slice([]int{2, 1}, func(i, j int) bool { defer rt.P("fixture.go:26:27 less")(); return false })
		return 1
	})
}

func main() {
	r, err := rt.RunSeq(nil, run)
	if err != nil {
		panic(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(r.Calls); err != nil {
		panic(err)
	}
}
`

// The kind dep-callback, from a build against the committed module to the resolved rows: the recorder says which calls a function of
// the dependency made, and only a row that lists the kind gets them.
func TestGoDepCallback(t *testing.T) {
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	files, err := goModuleFiles(abs, "dep")
	if err != nil {
		t.Fatal(err)
	}
	files["go.mod"] = []byte(strings.Replace(string(files["go.mod"]), "=> ../../../..", "=> "+abs, 1))
	files["fixture.go"] = []byte(depProgram)
	dir := t.TempDir()
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, trim := range []string{"-trimpath=false", "-trimpath"} {
		t.Run(trim, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "dep")
			build := exec.Command("go", "build", "-buildvcs=false", "-mod=readonly", "-gcflags=all=-l", trim, "-o", bin, ".")
			build.Dir, build.Env = dir, goModuleEnv(abs)
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build: %v\n%s", err, out)
			}
			out, err := exec.Command(bin).Output()
			if err != nil {
				t.Fatal(err)
			}
			var calls []rt.Call
			if err := json.Unmarshal(out, &calls); err != nil {
				t.Fatal(err)
			}
			var edges []truth.Edge
			via := map[string]string{}
			for _, c := range calls {
				if c.File == "" {
					continue
				}
				edges = append(edges, truth.Edge{Line: c.Line, Callee: c.Callee, Via: c.Via})
				via[c.Callee[strings.LastIndex(c.Callee, " ")+1:]] = c.Via
			}
			for name, want := range map[string]string{"func1": "dep", "func2": "dep", "func3": "dep", "direct": "", "less": "std", "load": "dep"} {
				if got, ok := via[name]; !ok || got != want {
					t.Errorf("%s: via %q (seen %v), want %q", name, got, ok, want)
				}
			}
			res, err := truth.GoLang.Resolve([]byte(depProgram), []string{"dep-callback", "std-callback"}, edges)
			if err != nil {
				t.Fatal(err)
			}
			kinds := map[string]string{}
			for _, r := range res {
				kinds[r.Callee[strings.LastIndex(r.Callee, " ")+1:]] = r.Kind
				if r.Kind == "dep-callback" && r.Via != "" {
					t.Errorf("%s: a dep-callback row with via %q", r.Callee, r.Via)
				}
			}
			for name, want := range map[string]string{"func1": "dep-callback", "func2": "dep-callback", "func3": "dep-callback", "direct": "", "less": "std-callback", "load": "dep-callback"} {
				if kinds[name] != want {
					t.Errorf("%s: kind %q, want %q", name, kinds[name], want)
				}
			}
			if _, err := truth.GoLang.Resolve([]byte(depProgram), []string{"std-callback"}, edges); err == nil {
				t.Error("a call from the dependency was accepted with dep-callback not listed")
			}
		})
	}
}
