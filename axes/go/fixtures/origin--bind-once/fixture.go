package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// origin--bind-once: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p *objInt
	var once sync.Once
	once.Do(func() {rt.P("fixture.go:20:10 func-lit")
		p = o
	})
	p.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p *objInt
	var once sync.Once
	once.Do(func() {rt.P("fixture.go:34:10 func-lit")
		p = o
	})
	p.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p *objInt
	var once sync.Once
	once.Do(func() {rt.P("fixture.go:48:10 func-lit")
		p = o
	})
	p.a = k
	sink(o.a)
}

type objString struct{ a string }

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p *objString
	var once sync.Once
	once.Do(func() {rt.P("fixture.go:64:10 func-lit")
		p = o
	})
	p.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p *objString
	var once sync.Once
	once.Do(func() {rt.P("fixture.go:78:10 func-lit")
		p = o
	})
	p.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:85:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p *objString
	var once sync.Once
	once.Do(func() {rt.P("fixture.go:92:10 func-lit")
		p = o
	})
	p.a = k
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
