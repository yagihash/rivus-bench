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
	x <<= 1
	sink(x)
}

func flow_op_right() {rt.P("fixture.go:34:6 flow_op_right")
	x := 10
	y := source()
	u := 30
	_ = u
	x += y
	x <<= 1
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:44:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	x += y
	x <<= 1
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_op_left": flow_op_left,
	"flow_op_right": flow_op_right,
	"ctrl_1": ctrl_1,
}
