package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--copy-inner: for each type a flow function and two controls, each of which differs from it in one line.

type UInt struct{ a int }

type InInt struct{ u *UInt }

type RInt struct{ in InInt }

func newRInt() *RInt {rt.P("fixture.go:13:6 newRInt")
	return &RInt{in: InInt{u: &UInt{a: 30}}}
}

func setInt(a, r *RInt) {rt.P("fixture.go:17:6 setInt")
	a.in = r.in
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	r := newRInt()
	r2 := newRInt()
	s, k := source(), 20
	_, _, _ = r2, s, k
	a := &RInt{}
	setInt(a, r)
	a.in.u.a = s
	sink(r.in.u.a)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	r := newRInt()
	r2 := newRInt()
	s, k := source(), 20
	_, _, _ = r2, s, k
	a := &RInt{}
	setInt(a, r)
	a.in.u.a = s
	sink(r2.in.u.a)
}

func ctrl2_int() {rt.P("fixture.go:43:6 ctrl2_int")
	r := newRInt()
	r2 := newRInt()
	s, k := source(), 20
	_, _, _ = r2, s, k
	a := &RInt{}
	setInt(a, r)
	a.in.u.a = k
	sink(r.in.u.a)
}

type UString struct{ a string }

type InString struct{ u *UString }

type RString struct{ in InString }

func newRString() *RString {rt.P("fixture.go:60:6 newRString")
	return &RString{in: InString{u: &UString{a: "c30"}}}
}

func setString(a, r *RString) {rt.P("fixture.go:64:6 setString")
	a.in = r.in
}

func flow_string() {rt.P("fixture.go:68:6 flow_string")
	r := newRString()
	r2 := newRString()
	s, k := sourceString(), "c20"
	_, _, _ = r2, s, k
	a := &RString{}
	setString(a, r)
	a.in.u.a = s
	sinkString(r.in.u.a)
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	r := newRString()
	r2 := newRString()
	s, k := sourceString(), "c20"
	_, _, _ = r2, s, k
	a := &RString{}
	setString(a, r)
	a.in.u.a = s
	sinkString(r2.in.u.a)
}

func ctrl2_string() {rt.P("fixture.go:90:6 ctrl2_string")
	r := newRString()
	r2 := newRString()
	s, k := sourceString(), "c20"
	_, _, _ = r2, s, k
	a := &RString{}
	setString(a, r)
	a.in.u.a = k
	sinkString(r.in.u.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
