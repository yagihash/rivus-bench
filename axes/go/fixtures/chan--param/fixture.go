package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// chan--param: for each type a flow function and its control, which differs from it in one line.

func workInt(v int, out chan int, done chan struct{}) {rt.P("fixture.go:7:6 workInt")
	out <- v
	done <- struct{}{}
}

func flow_int() {rt.P("fixture.go:12:6 flow_int")
	a, b := make(chan int, 1), make(chan int, 1)
	done := make(chan struct{})
	go workInt(source(), a, done)
	<-done
	go workInt(20, b, done)
	<-done
	sink(<-a)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	a, b := make(chan int, 1), make(chan int, 1)
	done := make(chan struct{})
	go workInt(source(), a, done)
	<-done
	go workInt(20, b, done)
	<-done
	sink(<-b)
}

func workString(v string, out chan string, done chan struct{}) {rt.P("fixture.go:32:6 workString")
	out <- v
	done <- struct{}{}
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	a, b := make(chan string, 1), make(chan string, 1)
	done := make(chan struct{})
	go workString(sourceString(), a, done)
	<-done
	go workString("c20", b, done)
	<-done
	sinkString(<-a)
}

func ctrl_string() {rt.P("fixture.go:47:6 ctrl_string")
	a, b := make(chan string, 1), make(chan string, 1)
	done := make(chan struct{})
	go workString(sourceString(), a, done)
	<-done
	go workString("c20", b, done)
	<-done
	sinkString(<-b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
