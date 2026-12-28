package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// late--task: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	s, t := 20, 20
	_ = t
	gate, done := make(chan struct{}), make(chan struct{})
	go func() {rt.P("fixture.go:11:5 func-lit")
		<-gate
		sink(s)
		close(done)
	}()
	s = source()
	close(gate)
	<-done
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	s, t := 20, 20
	_ = t
	gate, done := make(chan struct{}), make(chan struct{})
	go func() {rt.P("fixture.go:25:5 func-lit")
		<-gate
		sink(s)
		close(done)
	}()
	t = source()
	close(gate)
	<-done
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	s, t := "c20", "c20"
	_ = t
	gate, done := make(chan struct{}), make(chan struct{})
	go func() {rt.P("fixture.go:39:5 func-lit")
		<-gate
		sinkString(s)
		close(done)
	}()
	s = sourceString()
	close(gate)
	<-done
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	s, t := "c20", "c20"
	_ = t
	gate, done := make(chan struct{}), make(chan struct{})
	go func() {rt.P("fixture.go:53:5 func-lit")
		<-gate
		sinkString(s)
		close(done)
	}()
	t = sourceString()
	close(gate)
	<-done
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
