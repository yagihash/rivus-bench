package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// x op= y reads x, applies op and stores; a division by zero panics before the store.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	x, y := 7, 2
	if rt.D() {
		y = 0
	}
	x += 3
	x <<= 1
	x &^= 2
	s := "a"
	s += "b"
	rt.T(10 + len(s))
	x /= y
	rt.T(10 + x)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_op_left() {rt.P("fixture.go:24:6 flow_op_left")
	x := source()
	y := 20
	u := 30
	_ = u
	x += y
	sink(x)
}

func flow_op_right() {rt.P("fixture.go:33:6 flow_op_right")
	x := 10
	y := source()
	u := 30
	_ = u
	x += y
	sink(x)
}

func flow_op_left_string() {rt.P("fixture.go:42:6 flow_op_left_string")
	x := sourceString()
	y := "c20"
	u := "c30"
	_ = u
	x += y
	sinkString(x)
}

func flow_op_right_string() {rt.P("fixture.go:51:6 flow_op_right_string")
	x := "c10"
	y := sourceString()
	u := "c30"
	_ = u
	x += y
	sinkString(x)
}

func ctrl_1() {rt.P("fixture.go:60:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	x += y
	sink(x)
}

func ctrl_2() {rt.P("fixture.go:69:6 ctrl_2")
	x := "c10"
	y := "c20"
	u := sourceString()
	_ = u
	x += y
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_op_left": flow_op_left,
	"flow_op_right": flow_op_right,
	"flow_op_left_string": flow_op_left_string,
	"flow_op_right_string": flow_op_right_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
