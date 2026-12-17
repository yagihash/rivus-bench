package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--async-await: for each type a flow function and its control, which differs from it in one line.

type prInt struct{ v int }

type cfgInt struct {
	p prInt
	n int
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	a := source()
	b := cfgInt{p: prInt{v: 20}, n: 30}
	done := make(chan struct{})
	go func(a int, b cfgInt) {rt.P("fixture.go:18:5 func-lit")
		sink(a)
		close(done)
	}(a, b)
	<-done
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	a := source()
	b := cfgInt{p: prInt{v: 20}, n: 30}
	done := make(chan struct{})
	go func(a int, b cfgInt) {rt.P("fixture.go:29:5 func-lit")
		sink(b.p.v)
		close(done)
	}(a, b)
	<-done
}

type prString struct{ v string }

type cfgString struct {
	p prString
	n string
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	a := sourceString()
	b := cfgString{p: prString{v: "c20"}, n: "c30"}
	done := make(chan struct{})
	go func(a string, b cfgString) {rt.P("fixture.go:47:5 func-lit")
		sinkString(a)
		close(done)
	}(a, b)
	<-done
}

func ctrl_string() {rt.P("fixture.go:54:6 ctrl_string")
	a := sourceString()
	b := cfgString{p: prString{v: "c20"}, n: "c30"}
	done := make(chan struct{})
	go func(a string, b cfgString) {rt.P("fixture.go:58:5 func-lit")
		sinkString(b.p.v)
		close(done)
	}(a, b)
	<-done
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
