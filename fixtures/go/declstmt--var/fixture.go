package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A local var declaration, alone and grouped; initializers that call run in order.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	var a int = value(1)
	var (
		b    = value(2)
		c, e = pair()
	)
	var z int
	if rt.D() {
		var a = value(3)
		rt.T(10 + a)
	}
	rt.T(10 + a + b + c + e + z)
}

func value(n int) int {rt.P("fixture.go:21:6 value")
	rt.T(20 + n)
	return n
}

func pair() (int, int) {rt.P("fixture.go:26:6 pair")
	rt.T(30)
	return 4, 5
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_var_init() {rt.P("fixture.go:33:6 flow_var_init")
	var (
		y = source()
		z = 20
	)
	_ = z
	sink(y)
}

func flow_var_init_string() {rt.P("fixture.go:42:6 flow_var_init_string")
	var (
		y = sourceString()
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func ctrl_1() {rt.P("fixture.go:51:6 ctrl_1")
	var (
		y = 10
		z = source()
	)
	_ = z
	sink(y)
}

func ctrl_2() {rt.P("fixture.go:60:6 ctrl_2")
	var (
		y = "c10"
		z = sourceString()
	)
	_ = z
	sinkString(y)
}

var flowVariants = map[string]func(){
	"flow_var_init": flow_var_init,
	"flow_var_init_string": flow_var_init_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
