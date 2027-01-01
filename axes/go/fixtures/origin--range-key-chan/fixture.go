package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--range-key-chan: for each type a flow function and two controls, each of which differs from it in one line.

type HubInt struct{ subs map[chan int]struct{} }

func (h *HubInt) register(c chan int) {rt.P("fixture.go:9:18 HubInt.register")
	h.subs[c] = struct{}{}
}

func (h *HubInt) all(v int) {rt.P("fixture.go:13:18 HubInt.all")
	for c := range h.subs {
		c <- v
	}
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	c := make(chan int, 1)
	c2 := make(chan int, 1)
	s, k := source(), 20
	_ = s
	h := &HubInt{subs: map[chan int]struct{}{}}
	h.register(c)
	c2 <- k
	h.all(s)
	sink(<-c)
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	c := make(chan int, 1)
	c2 := make(chan int, 1)
	s, k := source(), 20
	_ = s
	h := &HubInt{subs: map[chan int]struct{}{}}
	h.register(c)
	c2 <- k
	h.all(s)
	sink(<-c2)
}

func ctrl2_int() {rt.P("fixture.go:43:6 ctrl2_int")
	c := make(chan int, 1)
	c2 := make(chan int, 1)
	s, k := source(), 20
	_ = s
	h := &HubInt{subs: map[chan int]struct{}{}}
	h.register(c)
	c2 <- k
	h.all(k)
	sink(<-c)
}

type HubString struct{ subs map[chan string]struct{} }

func (h *HubString) register(c chan string) {rt.P("fixture.go:57:21 HubString.register")
	h.subs[c] = struct{}{}
}

func (h *HubString) all(v string) {rt.P("fixture.go:61:21 HubString.all")
	for c := range h.subs {
		c <- v
	}
}

func flow_string() {rt.P("fixture.go:67:6 flow_string")
	c := make(chan string, 1)
	c2 := make(chan string, 1)
	s, k := sourceString(), "c20"
	_ = s
	h := &HubString{subs: map[chan string]struct{}{}}
	h.register(c)
	c2 <- k
	h.all(s)
	sinkString(<-c)
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	c := make(chan string, 1)
	c2 := make(chan string, 1)
	s, k := sourceString(), "c20"
	_ = s
	h := &HubString{subs: map[chan string]struct{}{}}
	h.register(c)
	c2 <- k
	h.all(s)
	sinkString(<-c2)
}

func ctrl2_string() {rt.P("fixture.go:91:6 ctrl2_string")
	c := make(chan string, 1)
	c2 := make(chan string, 1)
	s, k := sourceString(), "c20"
	_ = s
	h := &HubString{subs: map[chan string]struct{}{}}
	h.register(c)
	c2 <- k
	h.all(k)
	sinkString(<-c)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
