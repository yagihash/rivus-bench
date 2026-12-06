package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	defer note(1)
	defer func() {rt.P("fixture.go:8:8 func-lit")
		rt.T(5)
	}()
	if rt.D() {
		defer other()
	}
	rt.T(2)
	if rt.D() {
		rt.T(3)
		return
	}
	rt.T(4)
}

func note(n int) {rt.P("fixture.go:22:6 note")
	rt.T(10 + n)
}

func other() {rt.P("fixture.go:26:6 other")
	rt.T(20)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_call_store(p *int, v int) {rt.P("fixture.go:32:6 flow_defer_call_store")
	*p = v
}

func flow_defer_call_run(p *int, v int) {rt.P("fixture.go:36:6 flow_defer_call_run")
	defer flow_defer_call_store(p, v)
}

func flow_defer_call() {rt.P("fixture.go:40:6 flow_defer_call")
	x := 0
	a := source()
	u := 20
	_ = u
	flow_defer_call_run(&x, a)
	sink(x)
}

func flow_defer_call_string_store(p *string, v string) {rt.P("fixture.go:49:6 flow_defer_call_string_store")
	*p = v
}

func flow_defer_call_string_run(p *string, v string) {rt.P("fixture.go:53:6 flow_defer_call_string_run")
	defer flow_defer_call_string_store(p, v)
}

func flow_defer_call_string() {rt.P("fixture.go:57:6 flow_defer_call_string")
	x := ""
	a := sourceString()
	u := "c20"
	_ = u
	flow_defer_call_string_run(&x, a)
	sinkString(x)
}

func ctrl_1_store(p *int, v int) {rt.P("fixture.go:66:6 ctrl_1_store")
	*p = v
}

func ctrl_1_run(p *int, v int) {rt.P("fixture.go:70:6 ctrl_1_run")
	defer ctrl_1_store(p, v)
}

func ctrl_1() {rt.P("fixture.go:74:6 ctrl_1")
	x := 0
	a := 10
	u := source()
	_ = u
	ctrl_1_run(&x, a)
	sink(x)
}

func ctrl_2_store(p *string, v string) {rt.P("fixture.go:83:6 ctrl_2_store")
	*p = v
}

func ctrl_2_run(p *string, v string) {rt.P("fixture.go:87:6 ctrl_2_run")
	defer ctrl_2_store(p, v)
}

func ctrl_2() {rt.P("fixture.go:91:6 ctrl_2")
	x := ""
	a := "c10"
	u := sourceString()
	_ = u
	ctrl_2_run(&x, a)
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_defer_call": flow_defer_call,
	"flow_defer_call_string": flow_defer_call_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
