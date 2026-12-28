package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// chan--field: for each type a flow function and its control, which differs from it in one line.

type chansInt struct{ a, b chan int }

func workInt(v int, out chan int) {rt.P("fixture.go:9:6 workInt")
	out <- v
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	p := &chansInt{a: make(chan int), b: make(chan int)}
	go workInt(source(), p.a)
	x := <-p.a
	go workInt(20, p.b)
	y := <-p.b
	_, _ = x, y
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	p := &chansInt{a: make(chan int), b: make(chan int)}
	go workInt(source(), p.a)
	x := <-p.a
	go workInt(20, p.b)
	y := <-p.b
	_, _ = x, y
	sink(y)
}

type chansString struct{ a, b chan string }

func workString(v string, out chan string) {rt.P("fixture.go:35:6 workString")
	out <- v
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	p := &chansString{a: make(chan string), b: make(chan string)}
	go workString(sourceString(), p.a)
	x := <-p.a
	go workString("c20", p.b)
	y := <-p.b
	_, _ = x, y
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	p := &chansString{a: make(chan string), b: make(chan string)}
	go workString(sourceString(), p.a)
	x := <-p.a
	go workString("c20", p.b)
	y := <-p.b
	_, _ = x, y
	sinkString(y)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
