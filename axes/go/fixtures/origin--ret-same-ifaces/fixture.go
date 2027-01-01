package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-same-ifaces: for each type a flow function and two controls, each of which differs from it in one line.

type recInt struct{ last int }

func (x *recInt) write(v int) {rt.P("fixture.go:9:18 recInt.write")
	x.last = v
}

func (x *recInt) read() int {rt.P("fixture.go:13:18 recInt.read")
	return x.last
}

type CoreInt interface {
	write(int)
	read() int
}

func pairInt() (CoreInt, CoreInt) {rt.P("fixture.go:22:6 pairInt")
	c := &recInt{last: 30}
	return c, c
}

func flow_int() {rt.P("fixture.go:27:6 flow_int")
	a, b := pairInt()
	a2, b2 := pairInt()
	s, k := source(), 20
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(s)
	sink(a.read())
}

func ctrl_int() {rt.P("fixture.go:36:6 ctrl_int")
	a, b := pairInt()
	a2, b2 := pairInt()
	s, k := source(), 20
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(s)
	sink(a2.read())
}

func ctrl2_int() {rt.P("fixture.go:45:6 ctrl2_int")
	a, b := pairInt()
	a2, b2 := pairInt()
	s, k := source(), 20
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(k)
	sink(a.read())
}

type recString struct{ last string }

func (x *recString) write(v string) {rt.P("fixture.go:56:21 recString.write")
	x.last = v
}

func (x *recString) read() string {rt.P("fixture.go:60:21 recString.read")
	return x.last
}

type CoreString interface {
	write(string)
	read() string
}

func pairString() (CoreString, CoreString) {rt.P("fixture.go:69:6 pairString")
	c := &recString{last: "c30"}
	return c, c
}

func flow_string() {rt.P("fixture.go:74:6 flow_string")
	a, b := pairString()
	a2, b2 := pairString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(s)
	sinkString(a.read())
}

func ctrl_string() {rt.P("fixture.go:83:6 ctrl_string")
	a, b := pairString()
	a2, b2 := pairString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(s)
	sinkString(a2.read())
}

func ctrl2_string() {rt.P("fixture.go:92:6 ctrl2_string")
	a, b := pairString()
	a2, b2 := pairString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = a, a2, b2, s, k
	b.write(k)
	sinkString(a.read())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
