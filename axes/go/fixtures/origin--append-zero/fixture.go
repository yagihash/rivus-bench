package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--append-zero: for each type a flow function and two controls, each of which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	g := []int{30, 30}
	s, k := source(), 20
	_, _ = s, k
	_ = append(g[:0], s)
	sink(g[0])
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	g := []int{30, 30}
	s, k := source(), 20
	_, _ = s, k
	_ = append(g[:0:0], s)
	sink(g[0])
}

func ctrl2_int() {rt.P("fixture.go:23:6 ctrl2_int")
	g := []int{30, 30}
	s, k := source(), 20
	_, _ = s, k
	_ = append(g[:0], k)
	sink(g[0])
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	g := []string{"c30", "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	_ = append(g[:0], s)
	sinkString(g[0])
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	g := []string{"c30", "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	_ = append(g[:0:0], s)
	sinkString(g[0])
}

func ctrl2_string() {rt.P("fixture.go:47:6 ctrl2_string")
	g := []string{"c30", "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	_ = append(g[:0], k)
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
