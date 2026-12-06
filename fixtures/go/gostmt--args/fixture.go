package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"


// The arguments of the go statement are evaluated by the spawner, when the statement runs
// (1); the spawner changes x afterwards and the goroutine still has the old value.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	x := 1
	done := make(chan struct{})
	go note(x, done)
	x = 2
	if rt.D() {
		x = 3
	}
	<-done
	rt.T(10 + x)
}

func note(n int, done chan struct{}) {rt.P("fixture.go:21:6 note")
	rt.T(10 + n)
	close(done)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_args_at_statement(ch chan int, v int) {rt.P("fixture.go:28:6 flowSendflow_go_args_at_statement")
	ch <- v
}

func flow_go_args_at_statement() {rt.P("fixture.go:32:6 flow_go_args_at_statement")
	ch := make(chan int)
	a := source()
	go flowSendflow_go_args_at_statement(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flowSendflow_go_args_at_statement_string(ch chan string, v string) {rt.P("fixture.go:41:6 flowSendflow_go_args_at_statement_string")
	ch <- v
}

func flow_go_args_at_statement_string() {rt.P("fixture.go:45:6 flow_go_args_at_statement_string")
	ch := make(chan string)
	a := sourceString()
	go flowSendflow_go_args_at_statement_string(ch, a)
	a = "c20"
	r := <-ch
	sinkString(r)
}

func flowSendctrl_1(ch chan int, v int) {rt.P("fixture.go:54:6 flowSendctrl_1")
	ch <- v
}

func ctrl_1() {rt.P("fixture.go:58:6 ctrl_1")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1(ch, a)
	a = source()
	r := <-ch
	sink(r)
}

func flowSendctrl_2(ch chan string, v string) {rt.P("fixture.go:67:6 flowSendctrl_2")
	ch <- v
}

func ctrl_2() {rt.P("fixture.go:71:6 ctrl_2")
	ch := make(chan string)
	a := "c10"
	go flowSendctrl_2(ch, a)
	a = sourceString()
	r := <-ch
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_go_args_at_statement": flow_go_args_at_statement,
	"flow_go_args_at_statement_string": flow_go_args_at_statement_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
