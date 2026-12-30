package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--pick-branch: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type GInt struct{ p *objInt }

type DInt struct{ a, b GInt }

func setInt(o *objInt, v int) {rt.P("fixture.go:13:6 setInt")
	o.a = v
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	o3 := &objInt{a: 30}
	_, _, _ = o2, s, k
	d := DInt{a: GInt{o3}, b: GInt{o}}
	g := d.a
	if rt.D() {
		g = d.b
	}
	setInt(g.p, s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	o3 := &objInt{a: 30}
	_, _, _ = o2, s, k
	d := DInt{a: GInt{o3}, b: GInt{o}}
	g := d.a
	if rt.D() {
		g = d.b
	}
	setInt(g.p, s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:47:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	o3 := &objInt{a: 30}
	_, _, _ = o2, s, k
	d := DInt{a: GInt{o3}, b: GInt{o}}
	g := d.a
	if rt.D() {
		g = d.b
	}
	setInt(g.p, k)
	sink(o.a)
}

type objString struct{ a string }

type GString struct{ p *objString }

type DString struct{ a, b GString }

func setString(o *objString, v string) {rt.P("fixture.go:68:6 setString")
	o.a = v
}

func flow_string() {rt.P("fixture.go:72:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	o3 := &objString{a: "c30"}
	_, _, _ = o2, s, k
	d := DString{a: GString{o3}, b: GString{o}}
	g := d.a
	if rt.D() {
		g = d.b
	}
	setString(g.p, s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:87:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	o3 := &objString{a: "c30"}
	_, _, _ = o2, s, k
	d := DString{a: GString{o3}, b: GString{o}}
	g := d.a
	if rt.D() {
		g = d.b
	}
	setString(g.p, s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:102:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	o3 := &objString{a: "c30"}
	_, _, _ = o2, s, k
	d := DString{a: GString{o3}, b: GString{o}}
	g := d.a
	if rt.D() {
		g = d.b
	}
	setString(g.p, k)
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
