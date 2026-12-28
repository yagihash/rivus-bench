package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// chan--select: for each type a flow function and its control, which differs from it in one line.

func pickInt(a, b chan int) int {rt.P("fixture.go:7:6 pickInt")
	select {
	case v := <-a:
		return v
	case v := <-b:
		return v
	}
}

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	a, b := make(chan int, 1), make(chan int, 1)
	a <- source()
	b <- 20
	sink(pickInt(a, nil))
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	a, b := make(chan int, 1), make(chan int, 1)
	a <- source()
	b <- 20
	sink(pickInt(nil, b))
}

func pickString(a, b chan string) string {rt.P("fixture.go:30:6 pickString")
	select {
	case v := <-a:
		return v
	case v := <-b:
		return v
	}
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	a, b := make(chan string, 1), make(chan string, 1)
	a <- sourceString()
	b <- "c20"
	sinkString(pickString(a, nil))
}

func ctrl_string() {rt.P("fixture.go:46:6 ctrl_string")
	a, b := make(chan string, 1), make(chan string, 1)
	a <- sourceString()
	b <- "c20"
	sinkString(pickString(nil, b))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
