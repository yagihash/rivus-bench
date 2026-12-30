package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--pick-range: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type GInt struct{ p *objInt }

func setInt(o *objInt, v int) {rt.P("fixture.go:11:6 setInt")
	o.a = v
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	m := map[string]GInt{"a": {o}}
	for _, r := range m {
		setInt(r.p, s)
	}
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	m := map[string]GInt{"a": {o}}
	for _, r := range m {
		setInt(r.p, s)
	}
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	m := map[string]GInt{"a": {o}}
	for _, r := range m {
		setInt(r.p, k)
	}
	sink(o.a)
}

type objString struct{ a string }

type GString struct{ p *objString }

func setString(o *objString, v string) {rt.P("fixture.go:55:6 setString")
	o.a = v
}

func flow_string() {rt.P("fixture.go:59:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	m := map[string]GString{"a": {o}}
	for _, r := range m {
		setString(r.p, s)
	}
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	m := map[string]GString{"a": {o}}
	for _, r := range m {
		setString(r.p, s)
	}
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:83:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	m := map[string]GString{"a": {o}}
	for _, r := range m {
		setString(r.p, k)
	}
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
