package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--recv-any-arg: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func setAInt(x any, v int) {rt.P("fixture.go:9:6 setAInt")
	x.(*objInt).a = v
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:19:5 func-lit")
		c <- o
	}()
	setAInt(<-c, s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:32:5 func-lit")
		c <- o
	}()
	setAInt(<-c, s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:45:5 func-lit")
		c <- o
	}()
	setAInt(<-c, k)
	sink(o.a)
}

type objString struct{ a string }

func setAString(x any, v string) {rt.P("fixture.go:54:6 setAString")
	x.(*objString).a = v
}

func flow_string() {rt.P("fixture.go:58:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:64:5 func-lit")
		c <- o
	}()
	setAString(<-c, s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:77:5 func-lit")
		c <- o
	}()
	setAString(<-c, s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:84:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:90:5 func-lit")
		c <- o
	}()
	setAString(<-c, k)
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
