package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Shape interface {
	Area() int
}

type Square struct{}

type Circle struct{}

func (Square) Area() int {rt.P("fixture.go:13:15 Square.Area")
	rt.T(10)
	return 1
}

func (Circle) Area() int {rt.P("fixture.go:18:15 Circle.Area")
	rt.T(20)
	return 2
}

// s.Area() is one call site; it reaches Square.Area or Circle.Area, whichever dynamic
// type the decision stored in s.
func fixture() {rt.P("fixture.go:25:6 fixture")
	rt.T(1)
	var s Shape
	if rt.D() {
		s = Square{}
	} else {
		s = Circle{}
	}
	rt.T(2)
	n := s.Area()
	_ = n
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_dynamic_first_get interface{ get() int }

type flow_dynamic_first_x struct{ n int }

func (x flow_dynamic_first_x) get() int {rt.P("fixture.go:45:31 flow_dynamic_first_x.get")
	return x.n
}

type flow_dynamic_first_y struct{ n int }

func (y flow_dynamic_first_y) get() int {rt.P("fixture.go:51:31 flow_dynamic_first_y.get")
	return y.n + -5
}

func flow_dynamic_first() {rt.P("fixture.go:55:6 flow_dynamic_first")
	x := source()
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first_get = flow_dynamic_first_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_y{n: y}
	}
	r := i.get()
	sink(r)
}

type flow_dynamic_second_get interface{ get() int }

type flow_dynamic_second_x struct{ n int }

func (x flow_dynamic_second_x) get() int {rt.P("fixture.go:72:32 flow_dynamic_second_x.get")
	return x.n
}

type flow_dynamic_second_y struct{ n int }

func (y flow_dynamic_second_y) get() int {rt.P("fixture.go:78:32 flow_dynamic_second_y.get")
	return y.n + -5
}

func flow_dynamic_second() {rt.P("fixture.go:82:6 flow_dynamic_second")
	x := 10
	y := source()
	u := 30
	_ = u
	var i flow_dynamic_second_get = flow_dynamic_second_x{n: x}
	if rt.D() {
		i = flow_dynamic_second_y{n: y}
	}
	r := i.get()
	sink(r)
}

type flow_dynamic_first_string_get interface{ get() string }

type flow_dynamic_first_string_x struct{ n string }

func (x flow_dynamic_first_string_x) get() string {rt.P("fixture.go:99:38 flow_dynamic_first_string_x.get")
	return x.n
}

type flow_dynamic_first_string_y struct{ n string }

func (y flow_dynamic_first_string_y) get() string {rt.P("fixture.go:105:38 flow_dynamic_first_string_y.get")
	return y.n + "mark"
}

func flow_dynamic_first_string() {rt.P("fixture.go:109:6 flow_dynamic_first_string")
	x := sourceString()
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string_get = flow_dynamic_first_string_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

type flow_dynamic_second_string_get interface{ get() string }

type flow_dynamic_second_string_x struct{ n string }

func (x flow_dynamic_second_string_x) get() string {rt.P("fixture.go:126:39 flow_dynamic_second_string_x.get")
	return x.n
}

type flow_dynamic_second_string_y struct{ n string }

func (y flow_dynamic_second_string_y) get() string {rt.P("fixture.go:132:39 flow_dynamic_second_string_y.get")
	return y.n + "mark"
}

func flow_dynamic_second_string() {rt.P("fixture.go:136:6 flow_dynamic_second_string")
	x := "c10"
	y := sourceString()
	u := "c30"
	_ = u
	var i flow_dynamic_second_string_get = flow_dynamic_second_string_x{n: x}
	if rt.D() {
		i = flow_dynamic_second_string_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

type ctrl_1_get interface{ get() int }

type ctrl_1_x struct{ n int }

func (x ctrl_1_x) get() int {rt.P("fixture.go:153:19 ctrl_1_x.get")
	return x.n
}

type ctrl_1_y struct{ n int }

func (y ctrl_1_y) get() int {rt.P("fixture.go:159:19 ctrl_1_y.get")
	return y.n + -5
}

func ctrl_1() {rt.P("fixture.go:163:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	var i ctrl_1_get = ctrl_1_x{n: x}
	if rt.D() {
		i = ctrl_1_y{n: y}
	}
	r := i.get()
	sink(r)
}

type ctrl_2_get interface{ get() string }

type ctrl_2_x struct{ n string }

func (x ctrl_2_x) get() string {rt.P("fixture.go:180:19 ctrl_2_x.get")
	return x.n
}

type ctrl_2_y struct{ n string }

func (y ctrl_2_y) get() string {rt.P("fixture.go:186:19 ctrl_2_y.get")
	return y.n + "mark"
}

func ctrl_2() {rt.P("fixture.go:190:6 ctrl_2")
	x := "c10"
	y := "c20"
	u := sourceString()
	_ = u
	var i ctrl_2_get = ctrl_2_x{n: x}
	if rt.D() {
		i = ctrl_2_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_dynamic_first": flow_dynamic_first,
	"flow_dynamic_second": flow_dynamic_second,
	"flow_dynamic_first_string": flow_dynamic_first_string,
	"flow_dynamic_second_string": flow_dynamic_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
