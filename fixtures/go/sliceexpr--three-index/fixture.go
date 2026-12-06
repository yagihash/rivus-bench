package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	s := []int{1, 2, 3, 4}
	// s[0:2:2] limits the capacity to 2: an append has to copy, so it does not write s[2].
	t := s[0:2:2]
	t = append(t, 9)
	if rt.D() {
		u := s[0:2]
		u = append(u, 8)
		rt.T(10 + u[2])
	}
	rt.T(10 + s[2])
	rt.T(10 + cap(t))
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_three_keep() {rt.P("fixture.go:23:6 flow_three_keep")
	s := []int{10, source()}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func flow_three_keep_string() {rt.P("fixture.go:33:6 flow_three_keep_string")
	s := []string{"c10", sourceString()}
	t := s[0:1:1]
	c := "c30"
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:43:6 ctrl_1")
	s := []int{10, 20}
	t := s[0:1:1]
	c := source()
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:53:6 ctrl_2")
	s := []string{"c10", "c20"}
	t := s[0:1:1]
	c := sourceString()
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_three_keep": flow_three_keep,
	"flow_three_keep_string": flow_three_keep_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
