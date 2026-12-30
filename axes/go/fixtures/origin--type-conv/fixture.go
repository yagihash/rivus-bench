package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--type-conv: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type boxInt struct{ o *objInt }

type box2Int boxInt

type outerInt struct{ b *box2Int }

func putInt(x *outerInt, v int) {rt.P("fixture.go:15:6 putInt")
	x.b.o.a = v
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &boxInt{o}
	putInt(&outerInt{(*box2Int)(b)}, s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &boxInt{o}
	putInt(&outerInt{(*box2Int)(b)}, s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	b := &boxInt{o}
	putInt(&outerInt{(*box2Int)(b)}, k)
	sink(o.a)
}

type objString struct{ a string }

type boxString struct{ o *objString }

type box2String boxString

type outerString struct{ b *box2String }

func putString(x *outerString, v string) {rt.P("fixture.go:57:6 putString")
	x.b.o.a = v
}

func flow_string() {rt.P("fixture.go:61:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &boxString{o}
	putString(&outerString{(*box2String)(b)}, s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &boxString{o}
	putString(&outerString{(*box2String)(b)}, s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:81:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	b := &boxString{o}
	putString(&outerString{(*box2String)(b)}, k)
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
