package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// chan--param: for each type a flow function and its control, which differs from it in one line.

func workInt(v int, out chan int) {rt.P("fixture.go:7:6 workInt")
	out <- v
}

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	a, b := make(chan int), make(chan int)
	go workInt(source(), a)
	x := <-a
	go workInt(20, b)
	y := <-b
	_, _ = x, y
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	a, b := make(chan int), make(chan int)
	go workInt(source(), a)
	x := <-a
	go workInt(20, b)
	y := <-b
	_, _ = x, y
	sink(y)
}

func workString(v string, out chan string) {rt.P("fixture.go:31:6 workString")
	out <- v
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	a, b := make(chan string), make(chan string)
	go workString(sourceString(), a)
	x := <-a
	go workString("c20", b)
	y := <-b
	_, _ = x, y
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:45:6 ctrl_string")
	a, b := make(chan string), make(chan string)
	go workString(sourceString(), a)
	x := <-a
	go workString("c20", b)
	y := <-b
	_, _ = x, y
	sinkString(y)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
