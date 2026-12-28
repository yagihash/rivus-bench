package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// chan--field: for each type a flow function and its control, which differs from it in one line.

type chansInt struct{ a, b chan int }

func workInt(v int, out chan int, done chan struct{}) {rt.P("fixture.go:9:6 workInt")
	out <- v
	done <- struct{}{}
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	p := &chansInt{a: make(chan int, 1), b: make(chan int, 1)}
	done := make(chan struct{})
	go workInt(source(), p.a, done)
	<-done
	go workInt(20, p.b, done)
	<-done
	sink(<-p.a)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	p := &chansInt{a: make(chan int, 1), b: make(chan int, 1)}
	done := make(chan struct{})
	go workInt(source(), p.a, done)
	<-done
	go workInt(20, p.b, done)
	<-done
	sink(<-p.b)
}

type chansString struct{ a, b chan string }

func workString(v string, out chan string, done chan struct{}) {rt.P("fixture.go:36:6 workString")
	out <- v
	done <- struct{}{}
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	p := &chansString{a: make(chan string, 1), b: make(chan string, 1)}
	done := make(chan struct{})
	go workString(sourceString(), p.a, done)
	<-done
	go workString("c20", p.b, done)
	<-done
	sinkString(<-p.a)
}

func ctrl_string() {rt.P("fixture.go:51:6 ctrl_string")
	p := &chansString{a: make(chan string, 1), b: make(chan string, 1)}
	done := make(chan struct{})
	go workString(sourceString(), p.a, done)
	<-done
	go workString("c20", p.b, done)
	<-done
	sinkString(<-p.b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
