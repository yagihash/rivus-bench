package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Every variant ranges over a value of K=2 elements (the map: see below). The body marks
// the iteration (10+i for the iteration at index i) and asks two decisions: the first
// can `continue`, the second can `break`, so both iterations and an early exit are
// explored. 2 decisions x K=2 iterations = 4 rt.D() calls per run (limit 6).
func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	for i := range []int{1, 2} {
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

func flow_slice_first() {rt.P("fixture.go:27:6 flow_slice_first")
	s := []int{source(), 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_written() {rt.P("fixture.go:40:6 flow_slice_written")
	s := []int{10, 20}
	c := source()
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_slice_first_string() {rt.P("fixture.go:53:6 flow_slice_first_string")
	s := []string{sourceString(), "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_slice_written_string() {rt.P("fixture.go:66:6 flow_slice_written_string")
	s := []string{"c10", "c20"}
	c := sourceString()
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:79:6 ctrl_1")
	s := []int{10, source()}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:92:6 ctrl_2")
	s := []string{"c10", sourceString()}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_slice_first": flow_slice_first,
	"flow_slice_written": flow_slice_written,
	"flow_slice_first_string": flow_slice_first_string,
	"flow_slice_written_string": flow_slice_written_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
