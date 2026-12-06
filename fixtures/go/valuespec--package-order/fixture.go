package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The initialization follows the dependencies, not the order of the source: x calls f,
// which reads y, so y is initialized first and g runs before f.
var x = f()
var y = g()

func f() int {rt.P("fixture.go:10:6 f")
	rt.T(2)
	return y + 1
}

func g() int {rt.P("fixture.go:15:6 g")
	rt.T(1)
	return 1
}

func fixture() {rt.P("fixture.go:20:6 fixture")
	rt.T(3)
	if rt.D() {
		rt.T(10 + x)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

var first_flow_package_order_first int = second_flow_package_order_first + 20
var second_flow_package_order_first int = source()

func flow_package_order_first() {rt.P("fixture.go:33:6 flow_package_order_first")
	u := 30
	_ = u
	r := first_flow_package_order_first
	sink(r)
}

var first_flow_package_order_second int = second_flow_package_order_second + source()
var second_flow_package_order_second int = 10

func flow_package_order_second() {rt.P("fixture.go:43:6 flow_package_order_second")
	u := 30
	_ = u
	r := first_flow_package_order_second
	sink(r)
}

var first_flow_package_order_first_string string = second_flow_package_order_first_string + "c20"
var second_flow_package_order_first_string string = sourceString()

func flow_package_order_first_string() {rt.P("fixture.go:53:6 flow_package_order_first_string")
	u := "c30"
	_ = u
	r := first_flow_package_order_first_string
	sinkString(r)
}

var first_flow_package_order_second_string string = second_flow_package_order_second_string + sourceString()
var second_flow_package_order_second_string string = "c10"

func flow_package_order_second_string() {rt.P("fixture.go:63:6 flow_package_order_second_string")
	u := "c30"
	_ = u
	r := first_flow_package_order_second_string
	sinkString(r)
}

var first_ctrl_1 int = second_ctrl_1 + 20
var second_ctrl_1 int = 10

func ctrl_1() {rt.P("fixture.go:73:6 ctrl_1")
	u := source()
	_ = u
	r := first_ctrl_1
	sink(r)
}

var first_ctrl_2 string = second_ctrl_2 + "c20"
var second_ctrl_2 string = "c10"

func ctrl_2() {rt.P("fixture.go:83:6 ctrl_2")
	u := sourceString()
	_ = u
	r := first_ctrl_2
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_package_order_first": flow_package_order_first,
	"flow_package_order_second": flow_package_order_second,
	"flow_package_order_first_string": flow_package_order_first_string,
	"flow_package_order_second_string": flow_package_order_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
