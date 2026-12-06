package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A send clause on an unbuffered channel is ready only once a goroutine is receiving, so
// select waits for it. The receiver makes its mark before it receives, none after.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	ch := make(chan int)
	done := make(chan struct{})
	go receiver(ch, done)
	select {
	case ch <- 1:
		rt.T(2)
	}
	<-done
	rt.T(9)
}

func receiver(ch chan int, done chan struct{}) {rt.P("fixture.go:20:6 receiver")
	rt.T(5)
	<-ch
	close(done)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_handoff_recv(ch chan int, done chan int) {rt.P("fixture.go:28:6 flow_handoff_recv")
	v := <-ch
	done <- v
}

func flow_handoff() {rt.P("fixture.go:33:6 flow_handoff")
	ch := make(chan int)
	done := make(chan int)
	a := source()
	u := 20
	_ = u
	go flow_handoff_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func flow_handoff_string_recv(ch chan string, done chan string) {rt.P("fixture.go:47:6 flow_handoff_string_recv")
	v := <-ch
	done <- v
}

func flow_handoff_string() {rt.P("fixture.go:52:6 flow_handoff_string")
	ch := make(chan string)
	done := make(chan string)
	a := sourceString()
	u := "c20"
	_ = u
	go flow_handoff_string_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_1_recv(ch chan int, done chan int) {rt.P("fixture.go:66:6 ctrl_1_recv")
	v := <-ch
	done <- v
}

func ctrl_1() {rt.P("fixture.go:71:6 ctrl_1")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := source()
	_ = u
	go ctrl_1_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func ctrl_2_recv(ch chan string, done chan string) {rt.P("fixture.go:85:6 ctrl_2_recv")
	v := <-ch
	done <- v
}

func ctrl_2() {rt.P("fixture.go:90:6 ctrl_2")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := sourceString()
	_ = u
	go ctrl_2_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_handoff": flow_handoff,
	"flow_handoff_string": flow_handoff_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
