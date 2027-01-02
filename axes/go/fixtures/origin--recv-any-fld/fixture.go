package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--recv-any-fld: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type BInt struct{ v any }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:17:5 func-lit")
		c <- o
	}()
	b := &BInt{}
	b.v = <-c
	b.v.(*objInt).a = s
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
	b := &BInt{}
	b.v = <-c
	b.v.(*objInt).a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:47:5 func-lit")
		c <- o
	}()
	b := &BInt{}
	b.v = <-c
	b.v.(*objInt).a = k
	sink(o.a)
}

type objString struct{ a string }

type BString struct{ v any }

func flow_string() {rt.P("fixture.go:60:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:66:5 func-lit")
		c <- o
	}()
	b := &BString{}
	b.v = <-c
	b.v.(*objString).a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:81:5 func-lit")
		c <- o
	}()
	b := &BString{}
	b.v = <-c
	b.v.(*objString).a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:90:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	go func() {rt.P("fixture.go:96:5 func-lit")
		c <- o
	}()
	b := &BString{}
	b.v = <-c
	b.v.(*objString).a = k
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
