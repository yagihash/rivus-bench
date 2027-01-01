package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--range-key-hub: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type HubInt struct{ clients map[*objInt]bool }

func (h *HubInt) register(c *objInt) {rt.P("fixture.go:11:18 HubInt.register")
	h.clients[c] = true
}

func (h *HubInt) all(v int) {rt.P("fixture.go:15:18 HubInt.all")
	for c := range h.clients {
		c.a = v
	}
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	h := &HubInt{clients: map[*objInt]bool{}}
	h.register(o)
	h.all(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	h := &HubInt{clients: map[*objInt]bool{}}
	h.register(o)
	h.all(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:43:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	h := &HubInt{clients: map[*objInt]bool{}}
	h.register(o)
	h.all(k)
	sink(o.a)
}

type objString struct{ a string }

type HubString struct{ clients map[*objString]bool }

func (h *HubString) register(c *objString) {rt.P("fixture.go:58:21 HubString.register")
	h.clients[c] = true
}

func (h *HubString) all(v string) {rt.P("fixture.go:62:21 HubString.all")
	for c := range h.clients {
		c.a = v
	}
}

func flow_string() {rt.P("fixture.go:68:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	h := &HubString{clients: map[*objString]bool{}}
	h.register(o)
	h.all(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	h := &HubString{clients: map[*objString]bool{}}
	h.register(o)
	h.all(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:90:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	h := &HubString{clients: map[*objString]bool{}}
	h.register(o)
	h.all(k)
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
