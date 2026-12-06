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

func flowAsStringint(v int) string {rt.P("fixture.go:28:6 flowAsStringint")
	b := byte(v & 127)
	return string([]byte{b})
}

func flowAsStringstring(v string) string {rt.P("fixture.go:33:6 flowAsStringstring")
	return v
}

func flowAddRuneint(r int, ch rune) int {rt.P("fixture.go:37:6 flowAddRuneint")
	return int(ch)
}

func flowAddRunestring(r string, ch rune) string {rt.P("fixture.go:41:6 flowAddRunestring")
	return r + string(ch)
}

func flow_string_rune() {rt.P("fixture.go:45:6 flow_string_rune")
	x := source()
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func flow_string_rune_string() {rt.P("fixture.go:57:6 flow_string_rune_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:69:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:81:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_string_rune": flow_string_rune,
	"flow_string_rune_string": flow_string_rune_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
