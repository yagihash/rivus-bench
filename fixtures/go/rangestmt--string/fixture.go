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

func flowAsString(v any) string {rt.P("fixture.go:28:6 flowAsString")
	switch t := v.(type) {
	case int:
		b := byte(t & 127)
		return string([]byte{b})
	}
	return v.(string)
}

func flowAddRune(r any, ch rune) any {rt.P("fixture.go:37:6 flowAddRune")
	if _, ok := r.(int); ok {
		return int(ch)
	}
	return r.(string) + string(ch)
}

func flow_string_rune() {rt.P("fixture.go:44:6 flow_string_rune")
	x := source()
	u := 20
	_ = u
	s := flowAsString(x)
	var r any = 0
	for _, ch := range s {
		r = flowAddRune(r, ch)
	}
	sink(r.(int))
}

func flow_string_rune_string() {rt.P("fixture.go:56:6 flow_string_rune_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := flowAsString(x)
	var r any = ""
	for _, ch := range s {
		r = flowAddRune(r, ch)
	}
	sinkString(r.(string))
}

func ctrl_1() {rt.P("fixture.go:68:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := flowAsString(x)
	var r any = 0
	for _, ch := range s {
		r = flowAddRune(r, ch)
	}
	sink(r.(int))
}

func ctrl_2() {rt.P("fixture.go:80:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := flowAsString(x)
	var r any = ""
	for _, ch := range s {
		r = flowAddRune(r, ch)
	}
	sinkString(r.(string))
}

var flowVariants = map[string]func(){
	"flow_string_rune": flow_string_rune,
	"flow_string_rune_string": flow_string_rune_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
