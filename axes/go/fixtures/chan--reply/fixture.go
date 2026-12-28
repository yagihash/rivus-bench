package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// chan--reply: for each type a flow function and its control, which differs from it in one line.

type reqInt struct {
	s, t int
	c    chan int
}

func flow_int() {rt.P("fixture.go:12:6 flow_int")
	q := make(chan reqInt)
	reply := make(chan int)
	go func() {rt.P("fixture.go:15:5 func-lit")
		r := <-q
		r.c <- r.s
	}()
	q <- reqInt{source(), 20, reply}
	sink(<-reply)
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	q := make(chan reqInt)
	reply := make(chan int)
	go func() {rt.P("fixture.go:26:5 func-lit")
		r := <-q
		r.c <- r.s
	}()
	q <- reqInt{20, source(), reply}
	sink(<-reply)
}

type reqString struct {
	s, t string
	c    chan string
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	q := make(chan reqString)
	reply := make(chan string)
	go func() {rt.P("fixture.go:42:5 func-lit")
		r := <-q
		r.c <- r.s
	}()
	q <- reqString{sourceString(), "c20", reply}
	sinkString(<-reply)
}

func ctrl_string() {rt.P("fixture.go:50:6 ctrl_string")
	q := make(chan reqString)
	reply := make(chan string)
	go func() {rt.P("fixture.go:53:5 func-lit")
		r := <-q
		r.c <- r.s
	}()
	q <- reqString{"c20", sourceString(), reply}
	sinkString(<-reply)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
