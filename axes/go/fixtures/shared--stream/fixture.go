package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// shared--stream: for each type a flow function and its control, which differs from it in one line.

var aIntCh, bIntCh chan int

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	aIntCh, bIntCh = make(chan int), make(chan int)
	s := source()
	go func() {rt.P("fixture.go:12:5 func-lit")
		aIntCh <- s
		bIntCh <- 20
	}()
	x := <-aIntCh
	y := <-bIntCh
	_, _ = x, y
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	aIntCh, bIntCh = make(chan int), make(chan int)
	s := source()
	go func() {rt.P("fixture.go:25:5 func-lit")
		aIntCh <- s
		bIntCh <- 20
	}()
	x := <-aIntCh
	y := <-bIntCh
	_, _ = x, y
	sink(y)
}

var aStringCh, bStringCh chan string

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	aStringCh, bStringCh = make(chan string), make(chan string)
	s := sourceString()
	go func() {rt.P("fixture.go:40:5 func-lit")
		aStringCh <- s
		bStringCh <- "c20"
	}()
	x := <-aStringCh
	y := <-bStringCh
	_, _ = x, y
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:50:6 ctrl_string")
	aStringCh, bStringCh = make(chan string), make(chan string)
	s := sourceString()
	go func() {rt.P("fixture.go:53:5 func-lit")
		aStringCh <- s
		bStringCh <- "c20"
	}()
	x := <-aStringCh
	y := <-bStringCh
	_, _ = x, y
	sinkString(y)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
