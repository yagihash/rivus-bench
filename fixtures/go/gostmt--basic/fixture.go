package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	done := make(chan struct{})
	go worker(done)
	<-done
	rt.T(2)
}

func worker(done chan struct{}) {rt.P("fixture.go:13:6 worker")
	rt.T(5)
	if rt.D() {
		rt.T(6)
	}
	close(done)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_call(ch chan int, v int) {rt.P("fixture.go:23:6 flowSendflow_go_call")
	ch <- v
}

func flow_go_call() {rt.P("fixture.go:27:6 flow_go_call")
	ch := make(chan int)
	a := source()
	u := 20
	_ = u
	go flowSendflow_go_call(ch, a)
	r := <-ch
	sink(r)
}

func flowSendflow_go_call_string(ch chan string, v string) {rt.P("fixture.go:37:6 flowSendflow_go_call_string")
	ch <- v
}

func flow_go_call_string() {rt.P("fixture.go:41:6 flow_go_call_string")
	ch := make(chan string)
	a := sourceString()
	u := "c20"
	_ = u
	go flowSendflow_go_call_string(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendctrl_1(ch chan int, v int) {rt.P("fixture.go:51:6 flowSendctrl_1")
	ch <- v
}

func ctrl_1() {rt.P("fixture.go:55:6 ctrl_1")
	ch := make(chan int)
	a := 10
	u := source()
	_ = u
	go flowSendctrl_1(ch, a)
	r := <-ch
	sink(r)
}

func flowSendctrl_2(ch chan string, v string) {rt.P("fixture.go:65:6 flowSendctrl_2")
	ch <- v
}

func ctrl_2() {rt.P("fixture.go:69:6 ctrl_2")
	ch := make(chan string)
	a := "c10"
	u := sourceString()
	_ = u
	go flowSendctrl_2(ch, a)
	r := <-ch
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_go_call": flow_go_call,
	"flow_go_call_string": flow_go_call_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
