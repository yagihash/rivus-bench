package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--range-key-send: for each type a flow function and two controls, each of which differs from it in one line.

type ClientInt struct{ send chan int }

type HubInt struct{ clients map[*ClientInt]bool }

func (h *HubInt) register(c *ClientInt) {rt.P("fixture.go:11:18 HubInt.register")
	h.clients[c] = true
}

func (h *HubInt) all(v int) {rt.P("fixture.go:15:18 HubInt.all")
	for c := range h.clients {
		c.send <- v
	}
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	c := &ClientInt{send: make(chan int, 1)}
	c2 := &ClientInt{send: make(chan int, 1)}
	s, k := source(), 20
	_ = s
	h := &HubInt{clients: map[*ClientInt]bool{}}
	h.register(c)
	c2.send <- k
	h.all(s)
	sink(<-c.send)
}

func ctrl_int() {rt.P("fixture.go:33:6 ctrl_int")
	c := &ClientInt{send: make(chan int, 1)}
	c2 := &ClientInt{send: make(chan int, 1)}
	s, k := source(), 20
	_ = s
	h := &HubInt{clients: map[*ClientInt]bool{}}
	h.register(c)
	c2.send <- k
	h.all(s)
	sink(<-c2.send)
}

func ctrl2_int() {rt.P("fixture.go:45:6 ctrl2_int")
	c := &ClientInt{send: make(chan int, 1)}
	c2 := &ClientInt{send: make(chan int, 1)}
	s, k := source(), 20
	_ = s
	h := &HubInt{clients: map[*ClientInt]bool{}}
	h.register(c)
	c2.send <- k
	h.all(k)
	sink(<-c.send)
}

type ClientString struct{ send chan string }

type HubString struct{ clients map[*ClientString]bool }

func (h *HubString) register(c *ClientString) {rt.P("fixture.go:61:21 HubString.register")
	h.clients[c] = true
}

func (h *HubString) all(v string) {rt.P("fixture.go:65:21 HubString.all")
	for c := range h.clients {
		c.send <- v
	}
}

func flow_string() {rt.P("fixture.go:71:6 flow_string")
	c := &ClientString{send: make(chan string, 1)}
	c2 := &ClientString{send: make(chan string, 1)}
	s, k := sourceString(), "c20"
	_ = s
	h := &HubString{clients: map[*ClientString]bool{}}
	h.register(c)
	c2.send <- k
	h.all(s)
	sinkString(<-c.send)
}

func ctrl_string() {rt.P("fixture.go:83:6 ctrl_string")
	c := &ClientString{send: make(chan string, 1)}
	c2 := &ClientString{send: make(chan string, 1)}
	s, k := sourceString(), "c20"
	_ = s
	h := &HubString{clients: map[*ClientString]bool{}}
	h.register(c)
	c2.send <- k
	h.all(s)
	sinkString(<-c2.send)
}

func ctrl2_string() {rt.P("fixture.go:95:6 ctrl2_string")
	c := &ClientString{send: make(chan string, 1)}
	c2 := &ClientString{send: make(chan string, 1)}
	s, k := sourceString(), "c20"
	_ = s
	h := &HubString{clients: map[*ClientString]bool{}}
	h.register(c)
	c2.send <- k
	h.all(k)
	sinkString(<-c.send)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
