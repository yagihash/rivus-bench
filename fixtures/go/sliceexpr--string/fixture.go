package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := "hello"
	i := 1
	if rt.D() {
		i = 3
	}
	// Slicing a string gives a string; the omitted high bound is len(s).
	t := s[i:]
	rt.T(len(t))
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_string_substring() {rt.P("fixture.go:20:6 flow_string_substring")
	x := source()
	u := 20
	_ = u
	c := byte(x)
	s := string([]byte{c, 0})
	t := s[0:1]
	r := int(t[0])
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:31:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	c := byte(x)
	s := string([]byte{c, 0})
	t := s[0:1]
	r := int(t[0])
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_string_substring": flow_string_substring,
	"ctrl_1": ctrl_1,
}
