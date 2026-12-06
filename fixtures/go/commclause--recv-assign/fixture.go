package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The received value goes to an existing variable, not to a new one.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	ch <- 1
	v := 5
	if rt.D() {
		v = 6
	}
	select {
	case v = <-ch:
		rt.T(10 + v)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_recv_assign() {rt.P("fixture.go:23:6 flow_recv_assign")
	ch := make(chan int, 1)
	a := source()
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func flow_recv_assign_string() {rt.P("fixture.go:34:6 flow_recv_assign_string")
	ch := make(chan string, 1)
	a := sourceString()
	v := "c20"
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func ctrl_1() {rt.P("fixture.go:45:6 ctrl_1")
	ch := make(chan int, 1)
	a := 10
	v := source()
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func ctrl_2() {rt.P("fixture.go:56:6 ctrl_2")
	ch := make(chan string, 1)
	a := "c10"
	v := sourceString()
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

var flowVariants = map[string]func(){
	"flow_recv_assign": flow_recv_assign,
	"flow_recv_assign_string": flow_recv_assign_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
