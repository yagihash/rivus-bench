package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-2nd-iface: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type PInt interface{ Put(int) }

type RInt struct{ o *objInt }

func (r *RInt) Put(v int) {rt.P("fixture.go:13:16 RInt.Put")
	r.o.a = v
}

func secondInt(r *RInt) (bool, PInt) {rt.P("fixture.go:17:6 secondInt")
	return true, r
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	_, p := secondInt(&RInt{o})
	p.Put(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	_, p := secondInt(&RInt{o})
	p.Put(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	_, p := secondInt(&RInt{o})
	p.Put(k)
	sink(o.a)
}

type objString struct{ a string }

type PString interface{ Put(string) }

type RString struct{ o *objString }

func (r *RString) Put(v string) {rt.P("fixture.go:57:19 RString.Put")
	r.o.a = v
}

func secondString(r *RString) (bool, PString) {rt.P("fixture.go:61:6 secondString")
	return true, r
}

func flow_string() {rt.P("fixture.go:65:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	_, p := secondString(&RString{o})
	p.Put(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	_, p := secondString(&RString{o})
	p.Put(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:85:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	_, p := secondString(&RString{o})
	p.Put(k)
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
