package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := "abc"
	i := 0
	if rt.D() {
		i = 2
	}
	// Indexing a string gives a byte.
	rt.T(int(s[i]))
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_string_byte() {rt.P("fixture.go:19:6 flow_string_byte")
	x := source()
	u := 20
	_ = u
	c := byte(x)
	s := string([]byte{c})
	b := s[0]
	r := int(b)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:30:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	c := byte(x)
	s := string([]byte{c})
	b := s[0]
	r := int(b)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_string_byte": flow_string_byte,
	"ctrl_1": ctrl_1,
}
