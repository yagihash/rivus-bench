package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// One call is deferred per iteration with that iteration's i; they run in reverse order
// at the function exit, after rt.T(9).
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	for i := 0; i < 3; i++ {
		rt.T(2)
		defer note(i)
		if rt.D() {
			break
		}
	}
	rt.T(9)
}

func note(n int) {rt.P("fixture.go:19:6 note")
	rt.T(10 + n)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_lifo_store(p *int, v int) {rt.P("fixture.go:25:6 flow_defer_lifo_store")
	*p = v
}

func flow_defer_lifo_loop(p *int, xs [2]int) {rt.P("fixture.go:29:6 flow_defer_lifo_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_store(p, xs[i])
	}
}

func flow_defer_lifo() {rt.P("fixture.go:35:6 flow_defer_lifo")
	x := 0
	a := source()
	b := 20
	flow_defer_lifo_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo_string_store(p *string, v string) {rt.P("fixture.go:43:6 flow_defer_lifo_string_store")
	*p = v
}

func flow_defer_lifo_string_loop(p *string, xs [2]string) {rt.P("fixture.go:47:6 flow_defer_lifo_string_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string_store(p, xs[i])
	}
}

func flow_defer_lifo_string() {rt.P("fixture.go:53:6 flow_defer_lifo_string")
	x := ""
	a := sourceString()
	b := "c20"
	flow_defer_lifo_string_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_1_store(p *int, v int) {rt.P("fixture.go:61:6 ctrl_1_store")
	*p = v
}

func ctrl_1_loop(p *int, xs [2]int) {rt.P("fixture.go:65:6 ctrl_1_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1_store(p, xs[i])
	}
}

func ctrl_1() {rt.P("fixture.go:71:6 ctrl_1")
	x := 0
	a := 10
	b := source()
	ctrl_1_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_2_store(p *string, v string) {rt.P("fixture.go:79:6 ctrl_2_store")
	*p = v
}

func ctrl_2_loop(p *string, xs [2]string) {rt.P("fixture.go:83:6 ctrl_2_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2_store(p, xs[i])
	}
}

func ctrl_2() {rt.P("fixture.go:89:6 ctrl_2")
	x := ""
	a := "c10"
	b := sourceString()
	ctrl_2_loop(&x, [2]string{a, b})
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_defer_lifo": flow_defer_lifo,
	"flow_defer_lifo_string": flow_defer_lifo_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
