package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The deferred call note(x) takes x when the defer statement runs (1); the closure reads
// x when the function exits (2 or 3).
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	x := 1
	defer note(x)
	defer func() {rt.P("fixture.go:11:8 func-lit")
		rt.T(10 + x)
	}()
	x = 2
	if rt.D() {
		x = 3
	}
	rt.T(2)
}

func note(n int) {rt.P("fixture.go:21:6 note")
	rt.T(10 + n)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_args_at_statement_store(p *int, v int) {rt.P("fixture.go:27:6 flow_defer_args_at_statement_store")
	*p = v
}

func flow_defer_args_at_statement_args(p *int, x, y int) {rt.P("fixture.go:31:6 flow_defer_args_at_statement_args")
	defer flow_defer_args_at_statement_store(p, x)
	x = y
}

func flow_defer_args_at_statement() {rt.P("fixture.go:36:6 flow_defer_args_at_statement")
	x := 0
	a := source()
	b := 20
	flow_defer_args_at_statement_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement_string_store(p *string, v string) {rt.P("fixture.go:44:6 flow_defer_args_at_statement_string_store")
	*p = v
}

func flow_defer_args_at_statement_string_args(p *string, x, y string) {rt.P("fixture.go:48:6 flow_defer_args_at_statement_string_args")
	defer flow_defer_args_at_statement_string_store(p, x)
	x = y
}

func flow_defer_args_at_statement_string() {rt.P("fixture.go:53:6 flow_defer_args_at_statement_string")
	x := ""
	a := sourceString()
	b := "c20"
	flow_defer_args_at_statement_string_args(&x, a, b)
	sinkString(x)
}

func ctrl_1_store(p *int, v int) {rt.P("fixture.go:61:6 ctrl_1_store")
	*p = v
}

func ctrl_1_args(p *int, x, y int) {rt.P("fixture.go:65:6 ctrl_1_args")
	defer ctrl_1_store(p, x)
	x = y
}

func ctrl_1() {rt.P("fixture.go:70:6 ctrl_1")
	x := 0
	a := 10
	b := source()
	ctrl_1_args(&x, a, b)
	sink(x)
}

func ctrl_2_store(p *string, v string) {rt.P("fixture.go:78:6 ctrl_2_store")
	*p = v
}

func ctrl_2_args(p *string, x, y string) {rt.P("fixture.go:82:6 ctrl_2_args")
	defer ctrl_2_store(p, x)
	x = y
}

func ctrl_2() {rt.P("fixture.go:87:6 ctrl_2")
	x := ""
	a := "c10"
	b := sourceString()
	ctrl_2_args(&x, a, b)
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_defer_args_at_statement": flow_defer_args_at_statement,
	"flow_defer_args_at_statement_string": flow_defer_args_at_statement_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
