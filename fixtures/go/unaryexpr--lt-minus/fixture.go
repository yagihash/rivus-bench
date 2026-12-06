package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The unary operator rows. The operator is <- (the lexeme of the row's variant).

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 5
	} else {
		ch <- 6
	}
	v := <-ch
	rt.T(10 + v)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_recv_first() {rt.P("fixture.go:22:6 flow_recv_first")
	ch := make(chan int, 2)
	a := source()
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func flow_recv_second() {rt.P("fixture.go:42:6 flow_recv_second")
	ch := make(chan int, 2)
	a := 10
	b := source()
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func flow_recv_first_string() {rt.P("fixture.go:62:6 flow_recv_first_string")
	ch := make(chan string, 2)
	a := sourceString()
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func flow_recv_second_string() {rt.P("fixture.go:82:6 flow_recv_second_string")
	ch := make(chan string, 2)
	a := "c10"
	b := sourceString()
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:102:6 ctrl_1")
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := source()
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:122:6 ctrl_2")
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := sourceString()
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_recv_first": flow_recv_first,
	"flow_recv_second": flow_recv_second,
	"flow_recv_first_string": flow_recv_first_string,
	"flow_recv_second_string": flow_recv_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
