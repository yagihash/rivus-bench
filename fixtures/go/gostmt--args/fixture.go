package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"


// The arguments of the go statement are evaluated by the spawner, when the statement runs
// (1); the spawner changes x afterwards and the goroutine still has the old value.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	x := 1
	done := make(chan struct{})
	rt.G(12); go note(x, done)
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

func flowSend(ch chan int, v int) {rt.P("fixture.go:28:6 flowSend")
	ch <- v
}

func flow_go_args_at_statement() {rt.P("fixture.go:32:6 flow_go_args_at_statement")
	ch := make(chan int)
	a := source()
	rt.G(35); go flowSend(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:41:6 ctrl_1")
	ch := make(chan int)
	a := 10
	rt.G(44); go flowSend(ch, a)
	a = source()
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_go_args_at_statement": flow_go_args_at_statement,
	"ctrl_1": ctrl_1,
}
