package scale

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// checkRust is check-scale for Rust (PLAN §4.3): build with rustc the way take-truth does (the command line of a fixture with no
// dependency), run `-flows` with the source values of the meta, and compare the sinks that changed with the positive rows.
func checkRust(dir string, m Meta) error {
	out, err := exec.Command("rustc", "--version").Output()
	if err != nil {
		return fmt.Errorf("rustc --version: %v", err)
	}
	if v := strings.TrimPrefix(strings.TrimSpace(string(out)), "rustc "); v != m.Toolchain {
		return fmt.Errorf("%s: the toolchain is %q, the program was made for %q", dir, v, m.Toolchain)
	}
	tmp, err := os.MkdirTemp("", "scale-rust-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "bin")
	args := []string{"--edition=2024", "--crate-type=bin", "--crate-name=scalebench", "-C", "opt-level=0", "-C", "debuginfo=1",
		"-C", "debug-assertions=on", "-C", "overflow-checks=on", "-C", "panic=unwind", "--color=never", "-o", bin}
	if runtime.GOOS == "darwin" {
		args = append(args, "-C", "split-debuginfo=unpacked") // packed needs dsymutil, which the sandbox cannot run
	}
	cmd := exec.Command("rustc", append(args, "main.rs")...)
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: rustc: %v\n%s", dir, err, b)
	}
	if b, err := exec.Command(bin).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: run: %v\n%s", dir, err, b)
	}
	vals := make([]string, len(m.FlowSources))
	for i, v := range m.FlowSources {
		vals[i] = strconv.Itoa(v)
	}
	b, err := exec.Command(bin, "-flows", strings.Join(vals, ",")).Output()
	if err != nil {
		return fmt.Errorf("%s: run -flows: %v", dir, err)
	}
	return checkPasses(dir, b)
}

// passes: lane -> source id -> source value -> sink id -> the recorded value as JSON (a sink never reached is absent).
type passes map[string]map[string]map[string]map[string]json.RawMessage

// checkPasses is §4.3 rules 1 to 4, on the output of `-flows` and the flow.jsonl of dir. It does not depend on the language.
func checkPasses(dir string, out []byte) error {
	var ps passes
	if err := json.Unmarshal(out, &ps); err != nil {
		return fmt.Errorf("%s: -flows output: %v", dir, err)
	}
	f, err := os.Open(filepath.Join(dir, FlowFile))
	if err != nil {
		return err
	}
	defer f.Close()
	// rows: lane -> source -> sink -> flow
	rows := map[string]map[int]map[int]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r Flow
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			return fmt.Errorf("%s: %v", FlowFile, err)
		}
		p := strings.Split(r.ID, "-")
		if len(p) != 3 || p[0] != r.Type {
			return fmt.Errorf("%s: bad id %q", dir, r.ID)
		}
		k, e1 := strconv.Atoi(p[1])
		j, e2 := strconv.Atoi(p[2])
		if e1 != nil || e2 != nil {
			return fmt.Errorf("%s: bad id %q", dir, r.ID)
		}
		if rows[r.Type] == nil {
			rows[r.Type] = map[int]map[int]bool{}
		}
		if rows[r.Type][k] == nil {
			rows[r.Type][k] = map[int]bool{}
		}
		rows[r.Type][k][j] = rows[r.Type][k][j] || r.Flow
	}
	var errs []string
	for lane, byK := range rows {
		if len(ps[lane]) != len(byK) {
			errs = append(errs, fmt.Sprintf("%s: %d source ids run, %d in the rows", lane, len(ps[lane]), len(byK)))
		}
		sinksRun := map[string]bool{}
		defer func(lane string, sinksRun map[string]bool, byK map[int]map[int]bool) {
			for j := range sinksRun {
				n, _ := strconv.Atoi(j)
				known := false
				for _, bySink := range byK {
					if _, ok := bySink[n]; ok {
						known = true
					}
				}
				if !known {
					errs = append(errs, fmt.Sprintf("%s: sink %d has no row", lane, n))
				}
			}
		}(lane, sinksRun, byK)
		for kk, byV := range ps[lane] {
			k, _ := strconv.Atoi(kk)
			changed := map[string]bool{}
			seen := map[string]string{}
			for _, bySink := range byV {
				for j := range bySink {
					sinksRun[j] = true
				}
			}
			for j := range sinksRun {
				for _, bySink := range byV {
					v, ok := bySink[j]
					s := "null"
					if ok {
						s = string(v)
					}
					if p, have := seen[j]; have && p != s {
						changed[j] = true
					}
					seen[j] = s
				}
			}
			// a sink reached in one pass and not in another is a difference too (sinksRun is the union over this source's passes)
			for j, flow := range byK[k] {
				_, was := changed[strconv.Itoa(j)]
				if flow && !was {
					errs = append(errs, fmt.Sprintf("%s: source %d does not change sink %d, the row says it flows", lane, k, j))
				}
				if !flow && was {
					errs = append(errs, fmt.Sprintf("%s: control row (source %d, sink %d) changes", lane, k, j))
				}
			}
			for j := range changed {
				n, _ := strconv.Atoi(j)
				if _, ok := byK[k][n]; !ok {
					errs = append(errs, fmt.Sprintf("%s: source %d changes sink %d, which has no row", lane, k, n))
				}
			}
		}
	}
	for lane := range ps {
		if rows[lane] == nil {
			errs = append(errs, lane+": run, but no rows")
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("%s: the truth does not match the run:\n  %s", dir, strings.Join(errs, "\n  "))
	}
	return nil
}
