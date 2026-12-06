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

func flowText(v any) string {rt.P("fixture.go:19:6 flowText")
	if s, ok := v.(string); ok {
		return s
	}
	n := v.(int)
	c := byte(n)
	b := []byte{c}
	return string(b)
}

func flow_string_byte() {rt.P("fixture.go:29:6 flow_string_byte")
	x := source()
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	b := s[n-1]
	r := int(b)
	sink(r)
}

func flow_string_byte_string() {rt.P("fixture.go:40:6 flow_string_byte_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	b := s[n-1]
	r := string(b)
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:51:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := flowText(x)
	n := len(s)
	b := s[n-1]
	r := int(b)
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:62:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := flowText(x)
	n := len(s)
	b := s[n-1]
	r := string(b)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_string_byte": flow_string_byte,
	"flow_string_byte_string": flow_string_byte_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
