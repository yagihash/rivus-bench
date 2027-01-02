package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--bind-closure-read: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p *objInt
	f := func() {rt.P("fixture.go:15:7 func-lit")
		p = o
	}
	f()
	o.a = s
	sink(p.a)
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p *objInt
	f := func() {rt.P("fixture.go:29:7 func-lit")
		p = o
	}
	f()
	o2.a = s
	sink(p.a)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	var p *objInt
	f := func() {rt.P("fixture.go:43:7 func-lit")
		p = o
	}
	f()
	o.a = k
	sink(p.a)
}

type objString struct{ a string }

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p *objString
	f := func() {rt.P("fixture.go:59:7 func-lit")
		p = o
	}
	f()
	o.a = s
	sinkString(p.a)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p *objString
	f := func() {rt.P("fixture.go:73:7 func-lit")
		p = o
	}
	f()
	o2.a = s
	sinkString(p.a)
}

func ctrl2_string() {rt.P("fixture.go:81:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	var p *objString
	f := func() {rt.P("fixture.go:87:7 func-lit")
		p = o
	}
	f()
	o.a = k
	sinkString(p.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
