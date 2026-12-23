package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// shared--promise: for each type a flow function and its control, which differs from it in one line.

var aIntCh, bIntCh chan int

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	aIntCh, bIntCh = make(chan int, 1), make(chan int, 1)
	aIntCh <- source()
	bIntCh <- 20
	sink(<-aIntCh)
}

func ctrl_int() {rt.P("fixture.go:16:6 ctrl_int")
	aIntCh, bIntCh = make(chan int, 1), make(chan int, 1)
	aIntCh <- source()
	bIntCh <- 20
	sink(<-bIntCh)
}

var aStringCh, bStringCh chan string

func flow_string() {rt.P("fixture.go:25:6 flow_string")
	aStringCh, bStringCh = make(chan string, 1), make(chan string, 1)
	aStringCh <- sourceString()
	bStringCh <- "c20"
	sinkString(<-aStringCh)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	aStringCh, bStringCh = make(chan string, 1), make(chan string, 1)
	aStringCh <- sourceString()
	bStringCh <- "c20"
	sinkString(<-bStringCh)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
