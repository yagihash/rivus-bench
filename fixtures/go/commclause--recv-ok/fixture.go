package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// On a closed channel a receive is ready at once: with the buffered value if there is one
// (ok is true), else with the zero value (ok is false).
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 1
	}
	close(ch)
	select {
	case v, ok := <-ch:
		if ok {
			rt.T(10 + v)
		} else {
			rt.T(3)
		}
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_recv_ok_value() {rt.P("fixture.go:27:6 flow_recv_ok_value")
	ch := make(chan int, 1)
	a := source()
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func flow_recv_ok_closed() {rt.P("fixture.go:49:6 flow_recv_ok_closed")
	ch := make(chan int, 1)
	a := 10
	b := source()
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func flow_recv_ok_value_string() {rt.P("fixture.go:71:6 flow_recv_ok_value_string")
	ch := make(chan string, 1)
	a := sourceString()
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func flow_recv_ok_closed_string() {rt.P("fixture.go:93:6 flow_recv_ok_closed_string")
	ch := make(chan string, 1)
	a := "c10"
	b := sourceString()
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:115:6 ctrl_1")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := source()
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:137:6 ctrl_2")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := sourceString()
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_recv_ok_value": flow_recv_ok_value,
	"flow_recv_ok_closed": flow_recv_ok_closed,
	"flow_recv_ok_value_string": flow_recv_ok_value_string,
	"flow_recv_ok_closed_string": flow_recv_ok_closed_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
