package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// return 3 sets n to 3, then the deferred closure doubles it: the caller sees 6, or 8
// after the return 4 path. The mark 10+r shows the value the caller got.
func fixture() {rt.P("fixture.go:7:6 fixture")
	r := result()
	rt.T(10 + r)
}

func result() (n int) {rt.P("fixture.go:12:6 result")
	rt.T(1)
	defer func() {rt.P("fixture.go:14:8 func-lit")
		n *= 2
		rt.T(5)
	}()
	n = 1
	if rt.D() {
		rt.T(2)
		return 3
	}
	rt.T(3)
	return 4
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_result_named(a int) (r int) {rt.P("fixture.go:29:6 flow_defer_result_named")
	defer func() {rt.P("fixture.go:30:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result() {rt.P("fixture.go:36:6 flow_defer_result")
	a := source()
	u := 20
	_ = u
	r := flow_defer_result_named(a)
	sink(r)
}

func flow_defer_result_string_named(a string) (r string) {rt.P("fixture.go:44:6 flow_defer_result_string_named")
	defer func() {rt.P("fixture.go:45:8 func-lit")
		r += a
	}()
	return ""
}

func flow_defer_result_string() {rt.P("fixture.go:51:6 flow_defer_result_string")
	a := sourceString()
	u := "c20"
	_ = u
	r := flow_defer_result_string_named(a)
	sinkString(r)
}

func ctrl_1_named(a int) (r int) {rt.P("fixture.go:59:6 ctrl_1_named")
	defer func() {rt.P("fixture.go:60:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1() {rt.P("fixture.go:66:6 ctrl_1")
	a := 10
	u := source()
	_ = u
	r := ctrl_1_named(a)
	sink(r)
}

func ctrl_2_named(a string) (r string) {rt.P("fixture.go:74:6 ctrl_2_named")
	defer func() {rt.P("fixture.go:75:8 func-lit")
		r += a
	}()
	return ""
}

func ctrl_2() {rt.P("fixture.go:81:6 ctrl_2")
	a := "c10"
	u := sourceString()
	_ = u
	r := ctrl_2_named(a)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_defer_result": flow_defer_result,
	"flow_defer_result_string": flow_defer_result_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
