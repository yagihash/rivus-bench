package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)
	for v := range ch {
		rt.T(10 + v)
		if rt.D() {
			rt.T(3)
			continue
		}
		rt.T(4)
		if rt.D() {
			rt.T(5)
			break
		}
		rt.T(6)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_chan_recv() {rt.P("fixture.go:29:6 flow_chan_recv")
	ch := make(chan int, 1)
	a := source()
	u := 20
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func flow_chan_recv_string() {rt.P("fixture.go:43:6 flow_chan_recv_string")
	ch := make(chan string, 1)
	a := sourceString()
	u := "c20"
	_ = u
	ch <- a
	close(ch)
	r := ""
	for v := range ch {
		r = v
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:57:6 ctrl_1")
	ch := make(chan int, 1)
	a := 10
	u := source()
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:71:6 ctrl_2")
	ch := make(chan string, 1)
	a := "c10"
	u := sourceString()
	_ = u
	ch <- a
	close(ch)
	r := ""
	for v := range ch {
		r = v
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_chan_recv": flow_chan_recv,
	"flow_chan_recv_string": flow_chan_recv_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
