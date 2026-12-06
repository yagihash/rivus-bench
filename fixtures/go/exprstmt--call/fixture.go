package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A call used as a statement: the result is dropped, the call still runs.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	work(1)
	if rt.D() {
		work(2)
	}
	rt.T(9)
}

func work(n int) int {rt.P("fixture.go:15:6 work")
	rt.T(10 + n)
	return n
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_effect_work(p *int, v int) int {rt.P("fixture.go:22:6 flow_call_effect_work")
	*p = v
	return v
}

func flow_call_effect() {rt.P("fixture.go:27:6 flow_call_effect")
	x := 0
	a := source()
	u := 20
	_ = u
	flow_call_effect_work(&x, a)
	sink(x)
}

func flow_call_effect_string_work(p *string, v string) string {rt.P("fixture.go:36:6 flow_call_effect_string_work")
	*p = v
	return v
}

func flow_call_effect_string() {rt.P("fixture.go:41:6 flow_call_effect_string")
	x := ""
	a := sourceString()
	u := "c20"
	_ = u
	flow_call_effect_string_work(&x, a)
	sinkString(x)
}

func ctrl_1_work(p *int, v int) int {rt.P("fixture.go:50:6 ctrl_1_work")
	*p = v
	return v
}

func ctrl_1() {rt.P("fixture.go:55:6 ctrl_1")
	x := 0
	a := 10
	u := source()
	_ = u
	ctrl_1_work(&x, a)
	sink(x)
}

func ctrl_2_work(p *string, v string) string {rt.P("fixture.go:64:6 ctrl_2_work")
	*p = v
	return v
}

func ctrl_2() {rt.P("fixture.go:69:6 ctrl_2")
	x := ""
	a := "c10"
	u := sourceString()
	_ = u
	ctrl_2_work(&x, a)
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_call_effect": flow_call_effect,
	"flow_call_effect_string": flow_call_effect_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
