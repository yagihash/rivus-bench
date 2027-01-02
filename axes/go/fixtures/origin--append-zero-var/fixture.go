package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--append-zero-var: for each type a flow function and two controls, each of which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	g := []int{30, 30}
	s, k := source(), 20
	_, _ = s, k
	h := g[:0]
	h = append(h, s)
	sink(g[0])
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	g := []int{30, 30}
	s, k := source(), 20
	_, _ = s, k
	h := g[:0:0]
	h = append(h, s)
	sink(g[0])
}

func ctrl2_int() {rt.P("fixture.go:25:6 ctrl2_int")
	g := []int{30, 30}
	s, k := source(), 20
	_, _ = s, k
	h := g[:0]
	h = append(h, k)
	sink(g[0])
}

func flow_string() {rt.P("fixture.go:34:6 flow_string")
	g := []string{"c30", "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	h := g[:0]
	h = append(h, s)
	sinkString(g[0])
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	g := []string{"c30", "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	h := g[:0:0]
	h = append(h, s)
	sinkString(g[0])
}

func ctrl2_string() {rt.P("fixture.go:52:6 ctrl2_string")
	g := []string{"c30", "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	h := g[:0]
	h = append(h, k)
	sinkString(g[0])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
