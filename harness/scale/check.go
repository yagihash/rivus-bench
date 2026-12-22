package scale

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Pass is one run of a program with one source selected and given one value (the entries of the `-flows` document of the support
// file). Sinks maps a sink id to the value it recorded; a sink that was not reached is absent.
type Pass struct {
	Lane  string                     `json:"lane"`
	Src   int                        `json:"src"`
	Val   int                        `json:"val"`
	Sinks map[string]json.RawMessage `json:"sinks"`
}

// ReadFlows reads the rows of dir/flow.jsonl.
func ReadFlows(dir string) ([]Flow, error) {
	f, err := os.Open(filepath.Join(dir, FlowFile))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rows []Flow
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r Flow
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			return nil, fmt.Errorf("%s: %v", FlowFile, err)
		}
		rows = append(rows, r)
	}
	return rows, sc.Err()
}

// idParts splits a row id <lane>-<source id>-<sink id>.
func idParts(id string) (src, sink int, err error) {
	p := strings.Split(id, "-")
	if len(p) != 3 {
		return 0, 0, fmt.Errorf("bad id %q", id)
	}
	if src, err = strconv.Atoi(p[1]); err == nil {
		sink, err = strconv.Atoi(p[2])
	}
	return
}

// CheckPasses is the rule, language-neutral: for each lane and source id, the sinks whose recorded value differs
// between passes must be exactly the sinks of the positive rows of that source, no control row's sink may be among them, and every
// source and sink that ran has a row.
func CheckPasses(dir string, passes []Pass) error {
	rows, err := ReadFlows(dir)
	if err != nil {
		return err
	}
	type ls struct {
		lane string
		src  int
	}
	pos := map[ls]map[int]bool{}
	ctl := map[ls][]Flow{}
	rowSinks := map[string]map[int]bool{}
	for _, r := range rows {
		s, j, err := idParts(r.ID)
		if err != nil {
			return err
		}
		k := ls{r.Type, s}
		if pos[k] == nil {
			pos[k] = map[int]bool{}
		}
		if rowSinks[r.Type] == nil {
			rowSinks[r.Type] = map[int]bool{}
		}
		rowSinks[r.Type][j] = true
		if r.Flow {
			pos[k][j] = true
		} else {
			ctl[k] = append(ctl[k], r)
		}
	}
	// What each lane/source reached, built in one walk over the passes: a rescan of the passes for each sink would grow with the
	// product of the two.
	type reached struct {
		vals   map[string]bool // distinct recorded values
		passes int             // passes that reached the sink
	}
	got := map[ls]map[int]*reached{}
	passN := map[ls]int{}
	for _, p := range passes {
		k := ls{p.Lane, p.Src}
		if got[k] == nil {
			got[k] = map[int]*reached{}
		}
		passN[k]++
		for sj, v := range p.Sinks {
			j, err := strconv.Atoi(sj)
			if err != nil || sj != strconv.Itoa(j) { // "04" is not an id of the support file
				return fmt.Errorf("sink id %q", sj)
			}
			r := got[k][j]
			if r == nil {
				r = &reached{vals: map[string]bool{}}
				got[k][j] = r
			}
			r.vals[string(v)] = true
			r.passes++
		}
	}
	var keys []ls
	for k := range got {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].lane != keys[j].lane {
			return keys[i].lane < keys[j].lane
		}
		return keys[i].src < keys[j].src
	})
	var errs []string
	for _, k := range keys {
		changed := map[int]bool{}
		for j, r := range got[k] {
			n := len(r.vals)
			if r.passes < passN[k] { // null in some pass is a value of its own
				n++
			}
			if n > 1 {
				changed[j] = true
			}
			if !rowSinks[k.lane][j] {
				errs = append(errs, fmt.Sprintf("%s: sink %d has no row", k.lane, j))
			}
		}
		if len(pos[k]) == 0 && len(ctl[k]) == 0 {
			errs = append(errs, fmt.Sprintf("%s: source %d has no row", k.lane, k.src))
		}
		for j := range changed {
			if !pos[k][j] {
				errs = append(errs, fmt.Sprintf("%s: source %d changes sink %d, which has no positive row (a missing row)", k.lane, k.src, j))
			}
		}
		for j := range pos[k] {
			if !changed[j] {
				errs = append(errs, fmt.Sprintf("%s: positive row %s-%d-%d is not observed in a run", k.lane, k.lane, k.src, j))
			}
		}
		for _, c := range ctl[k] {
			if _, j, _ := idParts(c.ID); changed[j] {
				errs = append(errs, fmt.Sprintf("control row %s: source %d changes sink %d", c.ID, k.src, j))
			}
		}
	}
	for _, r := range rows {
		s, _, _ := idParts(r.ID)
		if _, ok := got[ls{r.Type, s}]; !ok {
			errs = append(errs, fmt.Sprintf("row %s: source %d was not run", r.ID, s))
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("the truth and the run differ:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}

// runFlows runs the command of a `-flows` run and returns its stdout; when it fails, the error carries what it printed on stderr,
// so CI shows why.
func runFlows(cmd *exec.Cmd) ([]byte, error) {
	out, err := cmd.Output()
	var ee *exec.ExitError
	if errors.As(err, &ee) && len(bytes.TrimSpace(ee.Stderr)) > 0 {
		return out, fmt.Errorf("%v\n%s", err, bytes.TrimSpace(ee.Stderr))
	}
	return out, err
}

// DecodePasses reads the document a `-flows` run prints.
func DecodePasses(out []byte) ([]Pass, error) {
	var ps []Pass
	if err := json.NewDecoder(bytes.NewReader(out)).Decode(&ps); err != nil {
		return nil, fmt.Errorf("the -flows output is not the expected JSON: %v", err)
	}
	return ps, nil
}
