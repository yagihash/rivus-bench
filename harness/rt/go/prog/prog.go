// Package prog is the runtime of the G15 programs: a source and a sink per call site, and the pass loop that runs
// every scenario once per source and per source value. It uses the exported API of package rt only (a separate package, so that the files
// that the Rust shared input hash covers stay as they are).
package prog

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// SinkRec is one call of a sink: its id and the value it got (the decimal of an int).
type SinkRec struct {
	ID  string `json:"id"`
	Val string `json:"val"`
}

// PassRun is one run of a scenario: the decision sequence it answered and what its sinks received.
type PassRun struct {
	Seq   []bool    `json:"seq"`
	Sinks []SinkRec `json:"sinks"`
}

// Obs is what the pass loop saw. Flows[scenario][source][i] is the runs of the i-th source value; Calls[scenario] is every call the
// probes saw in any run of the scenario, in the order first seen; Called[scenario] is the sorted ids of the sources that any run of the
// scenario called.
type Obs struct {
	Flows  map[string]map[string][][]PassRun `json:"flows"`
	Calls  map[string][]rt.Call              `json:"calls"`
	Called map[string][]string               `json:"called"`
	// Marks is set by the take, not the driver: the pairs (scenario--source--sink) whose sink takes more than one value over the probe
	// strings (ptake.Program.ProbeMarks).
	Marks map[string]bool `json:"-"`
}

var (
	mu      sync.Mutex
	active  string // the source of the current pass
	value   int    // its value
	ids     []string
	records []SinkRec
	called  map[string]bool // the sources that the runs of the scenario under way called
)

func konst(id string) int {
	for k, s := range ids {
		if s == id {
			return 10 * (k + 1)
		}
	}
	panic(fmt.Sprintf("prog: source %q is not one of the program's sources %v", id, ids))
}

// SourceAt is the int source of the call site id: the pass value in the pass of this source, else the constant 10*(k+1) of the site.
func SourceAt(id string) int {
	mu.Lock()
	defer mu.Unlock()
	if called != nil {
		called[id] = true
	}
	if id == active {
		return value
	}
	return konst(id)
}

// SourceStringAt is the string form of SourceAt: "src" and the decimal of the value.
func SourceStringAt(id string) string { return "src" + strconv.Itoa(SourceAt(id)) }

func record(id, v string) {
	mu.Lock()
	defer mu.Unlock()
	records = append(records, SinkRec{id, v})
}

// SinkAt records (id, v) for the sink at call site id.
func SinkAt(id string, v int) { record(id, strconv.Itoa(v)) }

// SinkStringAt is SinkAt for a string.
func SinkStringAt(id string, v string) { record(id, v) }

// explore walks all decision sequences of f like rt.Explore, with what the sinks got in each run; the all-false run is run again last and
// must agree with the first (the isolation check).
func explore(f func()) ([]PassRun, []rt.Call, error) {
	var out []PassRun
	var calls []rt.Call
	seen := map[rt.Call]bool{}
	one := func(prefix []bool) (rt.Run, PassRun, error) {
		r, err := rt.RunSeq(prefix, func() {
			mu.Lock()
			records = nil
			mu.Unlock()
			f()
		})
		mu.Lock()
		defer mu.Unlock()
		s := records
		if s == nil {
			s = []SinkRec{}
		}
		return r, PassRun{Seq: r.Answered, Sinks: s}, err
	}
	var walk func(prefix []bool) error
	walk = func(prefix []bool) error {
		r, p, err := one(prefix)
		if err != nil {
			return err
		}
		out = append(out, p)
		for _, c := range r.Calls {
			if !seen[c] {
				seen[c] = true
				calls = append(calls, c)
			}
		}
		for i := len(prefix); i < len(r.Answered); i++ {
			if err := walk(append(append([]bool{}, r.Answered[:i]...), true)); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk([]bool{}); err != nil {
		return nil, nil, err
	}
	_, again, err := one([]bool{})
	if err != nil {
		return nil, nil, err
	}
	if !reflect.DeepEqual(out[0], again) {
		return nil, nil, fmt.Errorf("prog: isolation check failed: the all-false run differs between first and last (state leaks between runs)")
	}
	return out, calls, nil
}

// Pick is the scenarios that the comma-separated names say (the driver's -scenarios argument); all of them when it is empty. A name
// that is not a scenario is an error.
func Pick(scenarios map[string]func(), names string) (map[string]func(), error) {
	if names == "" {
		return scenarios, nil
	}
	out := map[string]func(){}
	for _, n := range strings.Split(names, ",") {
		f, ok := scenarios[n]
		if !ok {
			return nil, fmt.Errorf("prog: %q is not a scenario of the program", n)
		}
		out[n] = f
	}
	return out, nil
}

// Run is the pass loop: for each scenario, each source of sources and each value of vals, it walks all decision sequences with that
// source taking the value and every other source its own constant. The sources are the ids of every source call site of the program.
func Run(scenarios map[string]func(), sources []string, vals []int) (Obs, error) {
	ids = append([]string{}, sources...)
	sort.Strings(ids)
	o := Obs{Flows: map[string]map[string][][]PassRun{}, Calls: map[string][]rt.Call{}, Called: map[string][]string{}}
	var names []string
	for n := range scenarios {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		o.Flows[n] = map[string][][]PassRun{}
		seen := map[rt.Call]bool{}
		mu.Lock()
		called = map[string]bool{}
		mu.Unlock()
		for _, s := range ids {
			for _, v := range vals {
				mu.Lock()
				active, value = s, v
				mu.Unlock()
				runs, calls, err := explore(scenarios[n])
				if err != nil {
					return Obs{}, fmt.Errorf("%s (source %s = %d): %w", n, s, v, err)
				}
				o.Flows[n][s] = append(o.Flows[n][s], runs)
				for _, c := range calls {
					if !seen[c] {
						seen[c] = true
						o.Calls[n] = append(o.Calls[n], c)
					}
				}
			}
		}
		mu.Lock()
		o.Called[n] = []string{}
		for s := range called {
			o.Called[n] = append(o.Called[n], s)
		}
		sort.Strings(o.Called[n])
		called = nil
		mu.Unlock()
	}
	mu.Lock()
	active = ""
	mu.Unlock()
	return o, nil
}
