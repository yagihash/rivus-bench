package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// late--method-task: for each type a flow function and its control, which differs from it in one line.

type jobInt struct{ a int }
func (j *jobInt) run(gate, done chan struct{}) {rt.P("fixture.go:8:18 jobInt.run")
	<-gate
	sink(j.a)
	close(done)
}

func flow_int() {rt.P("fixture.go:14:6 flow_int")
	o, p := &jobInt{a: 20}, &jobInt{a: 20}
	_ = p
	gate, done := make(chan struct{}), make(chan struct{})
	go o.run(gate, done)
	o.a = source()
	close(gate)
	<-done
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	o, p := &jobInt{a: 20}, &jobInt{a: 20}
	_ = p
	gate, done := make(chan struct{}), make(chan struct{})
	go o.run(gate, done)
	p.a = source()
	close(gate)
	<-done
}

type jobString struct{ a string }
func (j *jobString) run(gate, done chan struct{}) {rt.P("fixture.go:35:21 jobString.run")
	<-gate
	sinkString(j.a)
	close(done)
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	o, p := &jobString{a: "c20"}, &jobString{a: "c20"}
	_ = p
	gate, done := make(chan struct{}), make(chan struct{})
	go o.run(gate, done)
	o.a = sourceString()
	close(gate)
	<-done
}

func ctrl_string() {rt.P("fixture.go:51:6 ctrl_string")
	o, p := &jobString{a: "c20"}, &jobString{a: "c20"}
	_ = p
	gate, done := make(chan struct{}), make(chan struct{})
	go o.run(gate, done)
	p.a = sourceString()
	close(gate)
	<-done
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
