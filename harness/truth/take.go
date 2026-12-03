package truth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yagihash/rivus-bench/harness/gen"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
)

// driverOut is what a fixture's driver prints (harness/gen/driver.tmpl).
type driverOut struct {
	Mode string `json:"mode"`
	Runs []struct {
		Answered []bool `json:"answered"`
		Calls    []struct {
			Callee   string `json:"callee"`
			File     string `json:"file"`
			Line     int    `json:"line"`
			Col      int    `json:"col"`
			Via      string `json:"via"`
			ViaEntry string `json:"via_entry"`
			Stmt     int    `json:"stmt"`
		} `json:"calls"`
		End   string `json:"end"`
		Lines []int  `json:"lines"`
		Marks []int  `json:"marks"`
	} `json:"runs"`
}

// driveTimeout bounds one driver process, so a hanging fixture fails fast instead of waiting for the job limit.
const driveTimeout = 60 * time.Second

func drive(bin string, args ...string) ([]rt.Run, error) {
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), driveTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			err = fmt.Errorf("timed out after %s: %w", driveTimeout, err)
		}
		return nil, fmt.Errorf("driver %v: %w: %s", args, err, strings.TrimSpace(stderr.String()))
	}
	var o driverOut
	if err := json.Unmarshal(stdout.Bytes(), &o); err != nil {
		return nil, fmt.Errorf("driver output: %w", err)
	}
	var runs []rt.Run
	for _, r := range o.Runs {
		run := rt.Run{Marks: r.Marks, Lines: r.Lines, End: r.End, Answered: r.Answered}
		for _, c := range r.Calls {
			run.Calls = append(run.Calls, rt.Call{File: c.File, Line: c.Line, Col: c.Col, Callee: c.Callee, Via: c.Via, ViaEntry: c.ViaEntry, Stmt: c.Stmt})
		}
		runs = append(runs, run)
	}
	return runs, nil
}

// Walk walks the decision tree like rt.Explore, one run per call of run (the
// fresh_process path: one process per sequence).
func Walk(run func(prefix []bool) (rt.Run, error)) ([]rt.Run, error) {
	var runs []rt.Run
	var walk func(prefix []bool) error
	walk = func(prefix []bool) error {
		r, err := run(prefix)
		if err != nil {
			return err
		}
		runs = append(runs, r)
		for i := len(prefix); i < len(r.Answered); i++ {
			if err := walk(append(append([]bool{}, r.Answered[:i]...), true)); err != nil {
				return err
			}
		}
		return nil
	}
	return runs, walk([]bool{})
}

func explore(bin string, fresh bool) ([]rt.Run, error) {
	if !fresh {
		return drive(bin)
	}
	return Walk(func(p []bool) (rt.Run, error) {
		rs, err := drive(bin, "-seq", rt.FormatSeq(p))
		if err != nil || len(rs) != 1 {
			return rt.Run{}, fmt.Errorf("-seq %q: %v (%d runs)", rt.FormatSeq(p), err, len(rs))
		}
		return rs[0], nil
	})
}

// Fixture builds the lines of one fixture's cfg and calls truth from its runs.
func Fixture(id, src string, row table.Row, runs []rt.Run) (cfg []byte, calls []byte, err error) {
	type key struct {
		site, callee, via, entry string
		stmt                     int // an explicit call and a deferred one of the same line stay two edges
	}
	seen := map[key]bool{}
	var edges []Edge
	entry := ""
	for _, r := range runs {
		for _, c := range r.Calls {
			if c.File == "" { // called by the driver: the fixture's entry function
				entry = c.Callee
				continue
			}
			k := key{c.Site(), c.Callee, c.Via, c.ViaEntry, c.Stmt}
			if !seen[k] {
				seen[k] = true
				edges = append(edges, Edge{c.Line, c.Callee, c.Via, c.ViaEntry, c.Stmt})
			}
		}
	}
	if entry == "" {
		return nil, nil, fmt.Errorf("%s: the driver called no fixture function", id)
	}
	res, err := Resolve([]byte(src), row.ImplicitCalls, edges)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", id, err)
	}
	calls, err = callLines(id, "fixture.go", res, nil)
	if err != nil {
		return nil, nil, err
	}
	// the whole run, then one line per function (§2.4)
	cfg, err = Canon(map[string]any{"fixture": id, "func": entry, "runs": cfgRuns(runs), "scope": "run"})
	if err != nil {
		return nil, nil, err
	}
	proj, err := Projections([]byte(src), runs)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", id, err)
	}
	type projRun struct {
		D     [][]bool `json:"d"`
		Marks []int    `json:"marks"`
	}
	for _, fid := range sortedIDs(proj) {
		var pr []projRun
		for _, m := range proj[fid] {
			pr = append(pr, projRun{m.D, m.Marks})
		}
		b, err := Canon(map[string]any{"fixture": id, "func": fid, "runs": pr, "scope": "func"})
		if err != nil {
			return nil, nil, err
		}
		cfg = append(cfg, b...)
	}
	return cfg, calls, nil
}

type cfgRun struct {
	D     [][]bool `json:"d"`
	End   string   `json:"end"`
	Marks []int    `json:"marks"`
}

// cfgRuns merges the runs by (marks, end) (§2.4).
func cfgRuns(runs []rt.Run) []cfgRun {
	var cr []cfgRun
	for _, m := range rt.Merge(runs) {
		if m.Marks == nil {
			m.Marks = []int{}
		}
		cr = append(cr, cfgRun{m.D, m.End, m.Marks})
	}
	return cr
}

// callLines renders the resolved edges as the sorted lines of a calls file. extra, if
// not nil, adds fields to the line of edge i (the Dart "modes" of §3).
func callLines(id, file string, res []Resolved, extra func(i int) map[string]any) ([]byte, error) {
	var lines []string
	for i, r := range res {
		m := map[string]any{"callee": r.Callee, "fixture": id, "implicit": r.Implicit, "site": fmt.Sprintf("%s:%d:%d", file, r.Line, r.Col)}
		if r.Kind != "" {
			m["kind"] = r.Kind
		}
		if r.Stmt != 0 {
			m["stmt"] = fmt.Sprintf("%s:%d:%d", file, r.Stmt, r.StmtCol)
		}
		if r.Via != "" {
			m["via"], m["via_entry"] = r.Via, r.ViaEntry
		}
		if extra != nil {
			for k, v := range extra(i) {
				m[k] = v
			}
		}
		b, err := Canon(m)
		if err != nil {
			return nil, err
		}
		lines = append(lines, string(b))
	}
	sort.Strings(lines)
	return []byte(strings.Join(lines, "")), nil
}

var goLine = regexp.MustCompile(`(?m)^go\s+(\S+)\s*$`)

// Meta is truth/go/_meta.json.
func Meta(root string) ([]byte, error) {
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	m := goLine.FindSubmatch(mod)
	if m == nil {
		return nil, fmt.Errorf("go.mod has no go line")
	}
	ver, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		return nil, err
	}
	return Canon(map[string]any{"asserts": nil, "k_loop_bound": gen.K, "lang": "go", "lang_version": "go" + string(m[1]),
		"max_d": gen.MaxD, "schema": 1, "toolchain": strings.TrimSpace(string(ver))})
}

// Take builds and runs every fixture under fixtures/go and returns the truth files
// (name relative to truth/go -> content).
func Take(root string) (map[string][]byte, error) {
	rows, err := table.Load(filepath.Join(root, "templates", "go", "table.json"))
	if err != nil {
		return nil, err
	}
	byID := map[string]table.Row{}
	for _, r := range rows {
		if r.State == "template" {
			byID[gen.ID(r)] = r
		}
	}
	ents, err := os.ReadDir(filepath.Join(root, "fixtures", "go"))
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range ents {
		if e.IsDir() {
			ids = append(ids, e.Name())
		}
	}
	tmp, err := os.MkdirTemp("", "take-truth-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	type out struct{ cfg, calls []byte }
	outs := make([]out, len(ids))
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU()) // bounded workers
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			row, ok := byID[id]
			if !ok {
				errs[i] = fmt.Errorf("%s: fixture has no template row in the table", id)
				return
			}
			bin := filepath.Join(tmp, id)
			cmd := exec.Command("go", "build", "-gcflags=all=-l", "-o", bin, "./fixtures/go/"+id)
			cmd.Dir = root
			if b, err := cmd.CombinedOutput(); err != nil {
				errs[i] = fmt.Errorf("%s: build: %w\n%s", id, err, b)
				return
			}
			runs, err := explore(bin, row.FreshProcess)
			if err != nil {
				errs[i] = fmt.Errorf("%s: %w", id, err)
				return
			}
			src, err := os.ReadFile(filepath.Join(root, "fixtures", "go", id, "fixture.go"))
			if err != nil {
				errs[i] = err
				return
			}
			outs[i].cfg, outs[i].calls, errs[i] = Fixture(id, string(src), row, runs)
		}()
	}
	wg.Wait()
	files := map[string][]byte{}
	var msgs []string
	for i, id := range ids {
		if errs[i] != nil {
			msgs = append(msgs, errs[i].Error())
			continue
		}
		files[id+".cfg.jsonl"], files[id+".calls.jsonl"] = outs[i].cfg, outs[i].calls
	}
	if len(msgs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}
	if files["_meta.json"], err = Meta(root); err != nil {
		return nil, err
	}
	return files, nil
}

// Write writes the files to truth/go and removes the cfg/calls files of fixtures that
// no longer exist.
func Write(root string, files map[string][]byte) error { return WriteLang(root, "go", files) }

// WriteLang is Write for truth/<lang>.
func WriteLang(root, lang string, files map[string][]byte) error {
	dir := filepath.Join(root, "truth", lang)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		n := e.Name()
		if files[n] == nil && (strings.HasSuffix(n, ".cfg.jsonl") || strings.HasSuffix(n, ".calls.jsonl")) {
			if err := os.Remove(filepath.Join(dir, n)); err != nil {
				return err
			}
		}
	}
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Same reports the first name whose content differs between two takes.
func Same(a, b map[string][]byte) error {
	var names []string
	for n := range a {
		names = append(names, n)
	}
	for n := range b {
		if _, ok := a[n]; !ok {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		if !bytes.Equal(a[n], b[n]) {
			return fmt.Errorf("determinism: %s differs between two takes", n)
		}
	}
	return nil
}
