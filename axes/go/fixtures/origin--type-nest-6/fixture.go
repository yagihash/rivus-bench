package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--type-nest-6: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type PInt interface{ Put(int) }

type RInt struct{ o *objInt }

func (r *RInt) Put(v int) {rt.P("fixture.go:13:16 RInt.Put")
	r.o.a = v
}

type N1Int struct{ p PInt }

type N2Int struct{ n N1Int }

type N3Int struct{ n N2Int }

type N4Int struct{ n N3Int }

type N5Int struct{ n N4Int }

type N6Int struct{ n N5Int }

func putInt(x *N6Int, v int) {rt.P("fixture.go:29:6 putInt")
	x.n.n.n.n.n.p.Put(v)
}

func flow_int() {rt.P("fixture.go:33:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	putInt(&N6Int{N5Int{N4Int{N3Int{N2Int{N1Int{&RInt{o}}}}}}}, s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:42:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	putInt(&N6Int{N5Int{N4Int{N3Int{N2Int{N1Int{&RInt{o}}}}}}}, s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:51:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	putInt(&N6Int{N5Int{N4Int{N3Int{N2Int{N1Int{&RInt{o}}}}}}}, k)
	sink(o.a)
}

type objString struct{ a string }

type PString interface{ Put(string) }

type RString struct{ o *objString }

func (r *RString) Put(v string) {rt.P("fixture.go:66:19 RString.Put")
	r.o.a = v
}

type N1String struct{ p PString }

type N2String struct{ n N1String }

type N3String struct{ n N2String }

type N4String struct{ n N3String }

type N5String struct{ n N4String }

type N6String struct{ n N5String }

func putString(x *N6String, v string) {rt.P("fixture.go:82:6 putString")
	x.n.n.n.n.n.p.Put(v)
}

func flow_string() {rt.P("fixture.go:86:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	putString(&N6String{N5String{N4String{N3String{N2String{N1String{&RString{o}}}}}}}, s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:95:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	putString(&N6String{N5String{N4String{N3String{N2String{N1String{&RString{o}}}}}}}, s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:104:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	putString(&N6String{N5String{N4String{N3String{N2String{N1String{&RString{o}}}}}}}, k)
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
