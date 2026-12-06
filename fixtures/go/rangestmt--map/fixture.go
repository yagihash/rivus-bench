package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Every variant ranges over a value of K=2 elements (the map: see below). The body marks
// the iteration (10+i for the iteration at index i) and asks two decisions: the first
// can `continue`, the second can `break`, so both iterations and an early exit are
// explored. 2 decisions x K=2 iterations = 4 rt.D() calls per run (limit 6).
func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	// Go's map iteration order is random by specification. The loop never reads the key
	// or the value, and the marks come from a counter that is incremented first in the
	// body (so `continue` cannot skip it), not from the entries. Nothing observes the
	// order, so the two entries give the same decisions and marks (10, 11) in any order
	// and the fixture stays deterministic.
	m := map[string]int{"a": 1, "b": 2}
	i := -1
	for range m {
		i++
		rt.T(10 + i)
		if rt.D() {
			continue
		}
		rt.T(20 + i)
		if rt.D() {
			break
		}
		rt.T(30 + i)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_value() {rt.P("fixture.go:35:6 flow_map_value")
	m := map[int]int{20: source()}
	u := 30
	_ = u
	rk, rv := 0, 0
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sink(r)
}

func flow_map_key() {rt.P("fixture.go:50:6 flow_map_key")
	m := map[int]int{source(): 10}
	u := 30
	_ = u
	rk, rv := 0, 0
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sink(r)
}

func flow_map_value_string() {rt.P("fixture.go:65:6 flow_map_value_string")
	m := map[string]string{"c20": sourceString()}
	u := "c30"
	_ = u
	rk, rv := "", ""
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sinkString(r)
}

func flow_map_key_string() {rt.P("fixture.go:80:6 flow_map_key_string")
	m := map[string]string{sourceString(): "c10"}
	u := "c30"
	_ = u
	rk, rv := "", ""
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:95:6 ctrl_1")
	m := map[int]int{20: 10}
	u := source()
	_ = u
	rk, rv := 0, 0
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:110:6 ctrl_2")
	m := map[string]string{"c20": "c10"}
	u := sourceString()
	_ = u
	rk, rv := "", ""
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_map_value": flow_map_value,
	"flow_map_key": flow_map_key,
	"flow_map_value_string": flow_map_value_string,
	"flow_map_key_string": flow_map_key_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
