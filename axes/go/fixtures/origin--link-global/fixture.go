package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--link-global: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type BInt struct{ o *objInt }

var gInt = &objInt{}

var g2Int = &objInt{}

func (b *BInt) set(o *objInt) {rt.P("fixture.go:15:16 BInt.set")
	b.o = o
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	gInt.a, g2Int.a = 30, 30
	s, k := source(), 20
	_, _ = s, k
	b := &BInt{}
	b.set(gInt)
	b.o.a = s
	sink(gInt.a)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	gInt.a, g2Int.a = 30, 30
	s, k := source(), 20
	_, _ = s, k
	b := &BInt{}
	b.set(gInt)
	b.o.a = s
	sink(g2Int.a)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	gInt.a, g2Int.a = 30, 30
	s, k := source(), 20
	_, _ = s, k
	b := &BInt{}
	b.set(gInt)
	b.o.a = k
	sink(gInt.a)
}

type objString struct{ a string }

type BString struct{ o *objString }

var gString = &objString{}

var g2String = &objString{}

func (b *BString) set(o *objString) {rt.P("fixture.go:57:19 BString.set")
	b.o = o
}

func flow_string() {rt.P("fixture.go:61:6 flow_string")
	gString.a, g2String.a = "c30", "c30"
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := &BString{}
	b.set(gString)
	b.o.a = s
	sinkString(gString.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	gString.a, g2String.a = "c30", "c30"
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := &BString{}
	b.set(gString)
	b.o.a = s
	sinkString(g2String.a)
}

func ctrl2_string() {rt.P("fixture.go:81:6 ctrl2_string")
	gString.a, g2String.a = "c30", "c30"
	s, k := sourceString(), "c20"
	_, _ = s, k
	b := &BString{}
	b.set(gString)
	b.o.a = k
	sinkString(gString.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
