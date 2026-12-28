package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// chan--of-chan: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	a, b := make(chan int, 1), make(chan int, 1)
	cc := make(chan chan int)
	done := make(chan struct{})
	go func() {rt.P("fixture.go:11:5 func-lit")
		c := <-cc
		c <- source()
		close(done)
	}()
	b <- 20
	cc <- a
	<-done
	sink(<-a)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	a, b := make(chan int, 1), make(chan int, 1)
	cc := make(chan chan int)
	done := make(chan struct{})
	go func() {rt.P("fixture.go:26:5 func-lit")
		c := <-cc
		c <- source()
		close(done)
	}()
	b <- 20
	cc <- a
	<-done
	sink(<-b)
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	a, b := make(chan string, 1), make(chan string, 1)
	cc := make(chan chan string)
	done := make(chan struct{})
	go func() {rt.P("fixture.go:41:5 func-lit")
		c := <-cc
		c <- sourceString()
		close(done)
	}()
	b <- "c20"
	cc <- a
	<-done
	sinkString(<-a)
}

func ctrl_string() {rt.P("fixture.go:52:6 ctrl_string")
	a, b := make(chan string, 1), make(chan string, 1)
	cc := make(chan chan string)
	done := make(chan struct{})
	go func() {rt.P("fixture.go:56:5 func-lit")
		c := <-cc
		c <- sourceString()
		close(done)
	}()
	b <- "c20"
	cc <- a
	<-done
	sinkString(<-b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
