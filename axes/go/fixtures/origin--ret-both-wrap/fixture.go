package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-both-wrap: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type TxInt struct{ o *objInt }

type RepoInt struct{ o *objInt }

func bothInt() (*TxInt, *RepoInt) {rt.P("fixture.go:13:6 bothInt")
	x := &objInt{a: 30}
	return &TxInt{x}, &RepoInt{x}
}

func wrapBothInt() (*TxInt, *RepoInt) {rt.P("fixture.go:18:6 wrapBothInt")
	return bothInt()
}

func flow_int() {rt.P("fixture.go:22:6 flow_int")
	tx, r := wrapBothInt()
	tx2, r2 := wrapBothInt()
	s, k := source(), 20
	_, _, _, _, _ = r, tx2, r2, s, k
	tx.o.a = s
	sink(r.o.a)
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	tx, r := wrapBothInt()
	tx2, r2 := wrapBothInt()
	s, k := source(), 20
	_, _, _, _, _ = r, tx2, r2, s, k
	tx.o.a = s
	sink(r2.o.a)
}

func ctrl2_int() {rt.P("fixture.go:40:6 ctrl2_int")
	tx, r := wrapBothInt()
	tx2, r2 := wrapBothInt()
	s, k := source(), 20
	_, _, _, _, _ = r, tx2, r2, s, k
	tx.o.a = k
	sink(r.o.a)
}

type objString struct{ a string }

type TxString struct{ o *objString }

type RepoString struct{ o *objString }

func bothString() (*TxString, *RepoString) {rt.P("fixture.go:55:6 bothString")
	x := &objString{a: "c30"}
	return &TxString{x}, &RepoString{x}
}

func wrapBothString() (*TxString, *RepoString) {rt.P("fixture.go:60:6 wrapBothString")
	return bothString()
}

func flow_string() {rt.P("fixture.go:64:6 flow_string")
	tx, r := wrapBothString()
	tx2, r2 := wrapBothString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = r, tx2, r2, s, k
	tx.o.a = s
	sinkString(r.o.a)
}

func ctrl_string() {rt.P("fixture.go:73:6 ctrl_string")
	tx, r := wrapBothString()
	tx2, r2 := wrapBothString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = r, tx2, r2, s, k
	tx.o.a = s
	sinkString(r2.o.a)
}

func ctrl2_string() {rt.P("fixture.go:82:6 ctrl2_string")
	tx, r := wrapBothString()
	tx2, r2 := wrapBothString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = r, tx2, r2, s, k
	tx.o.a = k
	sinkString(r.o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
