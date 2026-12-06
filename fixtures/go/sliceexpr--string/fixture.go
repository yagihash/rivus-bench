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

func flowText(v any) string {rt.P("fixture.go:20:6 flowText")
	if s, ok := v.(string); ok {
		return s
	}
	n := v.(int)
	c := byte(n)
	b := []byte{c}
	return string(b)
}

func flow_string_substring() {rt.P("fixture.go:30:6 flow_string_substring")
	x := source()
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring_string() {rt.P("fixture.go:41:6 flow_string_substring_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:52:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:63:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_string_substring": flow_string_substring,
	"flow_string_substring_string": flow_string_substring_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
