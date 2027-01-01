package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-same-iface: for each type a flow function and two controls, each of which differs from it in one line.

type recInt struct{ last int }

func (x *recInt) write(v int) {rt.P("fixture.go:9:18 recInt.write")
	x.last = v
}

type CoreInt interface{ write(int) }

func pairInt() (*recInt, CoreInt) {rt.P("fixture.go:15:6 pairInt")
	c := &recInt{last: 30}
	return c, c
}

func flow_int() {rt.P("fixture.go:20:6 flow_int")
	a, b := pairInt()
	a2, b2 := pairInt()
	s, k := source(), 20
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(s)
	sink(a.last)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	a, b := pairInt()
	a2, b2 := pairInt()
	s, k := source(), 20
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(s)
	sink(a2.last)
}

func ctrl2_int() {rt.P("fixture.go:38:6 ctrl2_int")
	a, b := pairInt()
	a2, b2 := pairInt()
	s, k := source(), 20
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(k)
	sink(a.last)
}

type recString struct{ last string }

func (x *recString) write(v string) {rt.P("fixture.go:49:21 recString.write")
	x.last = v
}

type CoreString interface{ write(string) }

func pairString() (*recString, CoreString) {rt.P("fixture.go:55:6 pairString")
	c := &recString{last: "c30"}
	return c, c
}

func flow_string() {rt.P("fixture.go:60:6 flow_string")
	a, b := pairString()
	a2, b2 := pairString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(s)
	sinkString(a.last)
}

func ctrl_string() {rt.P("fixture.go:69:6 ctrl_string")
	a, b := pairString()
	a2, b2 := pairString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(s)
	sinkString(a2.last)
}

func ctrl2_string() {rt.P("fixture.go:78:6 ctrl2_string")
	a, b := pairString()
	a2, b2 := pairString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(k)
	sinkString(a.last)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
