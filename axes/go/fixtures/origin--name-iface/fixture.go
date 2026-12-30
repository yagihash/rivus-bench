package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--name-iface: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ a int }

type PInt interface{ Put(int) }

type VInt struct{ o *OInt }

func (v *VInt) Put(s int) {rt.P("fixture.go:13:16 VInt.Put")
	v.o.a = s
}

type DInt struct{ i PInt }

func putIInt(p PInt, s int) {rt.P("fixture.go:19:6 putIInt")
	p.Put(s)
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := &DInt{i: &VInt{o}}
	k := h
	s, c := source(), 20
	_, _, _ = o2, s, c
	putIInt(k.i, s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:34:6 ctrl_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := &DInt{i: &VInt{o}}
	k := h
	s, c := source(), 20
	_, _, _ = o2, s, c
	putIInt(k.i, s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:45:6 ctrl2_int")
	o := &OInt{a: 30}
	o2 := &OInt{a: 30}
	h := &DInt{i: &VInt{o}}
	k := h
	s, c := source(), 20
	_, _, _ = o2, s, c
	putIInt(k.i, c)
	sink(o.a)
}

type OString struct{ a string }

type PString interface{ Put(string) }

type VString struct{ o *OString }

func (v *VString) Put(s string) {rt.P("fixture.go:62:19 VString.Put")
	v.o.a = s
}

type DString struct{ i PString }

func putIString(p PString, s string) {rt.P("fixture.go:68:6 putIString")
	p.Put(s)
}

func flow_string() {rt.P("fixture.go:72:6 flow_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := &DString{i: &VString{o}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _ = o2, s, c
	putIString(k.i, s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:83:6 ctrl_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := &DString{i: &VString{o}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _ = o2, s, c
	putIString(k.i, s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:94:6 ctrl2_string")
	o := &OString{a: "c30"}
	o2 := &OString{a: "c30"}
	h := &DString{i: &VString{o}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _ = o2, s, c
	putIString(k.i, c)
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
