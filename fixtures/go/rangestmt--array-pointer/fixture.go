package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Every variant ranges over a value of K=2 elements (the map: see below). The body marks
// the iteration (10+i for the iteration at index i) and asks two decisions: the first
// can `continue`, the second can `break`, so both iterations and an early exit are
// explored. 2 decisions x K=2 iterations = 4 rt.D() calls per run (limit 6).
func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	for i := range &[2]int{1, 2} {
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

func flow_pointer_first() {rt.P("fixture.go:27:6 flow_pointer_first")
	a := [2]int{source(), 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_pointer_written() {rt.P("fixture.go:41:6 flow_pointer_written")
	a := [2]int{10, 20}
	c := source()
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:55:6 ctrl_1")
	a := [2]int{10, source()}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_pointer_first": flow_pointer_first,
	"flow_pointer_written": flow_pointer_written,
	"ctrl_1": ctrl_1,
}
