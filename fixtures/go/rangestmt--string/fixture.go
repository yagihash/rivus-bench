package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Every variant ranges over a value of K=2 elements (the map: see below). The body marks
// the iteration (10+i for the iteration at index i) and asks two decisions: the first
// can `continue`, the second can `break`, so both iterations and an early exit are
// explored. 2 decisions x K=2 iterations = 4 rt.D() calls per run (limit 6).
func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	// "éa": é is 2 bytes, so the index i steps 0 then 2 and the marks are 10 and 12.
	for i := range "éa" {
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

func flow_string_rune() {rt.P("fixture.go:28:6 flow_string_rune")
	x := source()
	u := 20
	_ = u
	c := byte(x & 127)
	s := string([]byte{c})
	r := 0
	for _, ch := range s {
		r = int(ch)
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:41:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	c := byte(x & 127)
	s := string([]byte{c})
	r := 0
	for _, ch := range s {
		r = int(ch)
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_string_rune": flow_string_rune,
	"ctrl_1": ctrl_1,
}
