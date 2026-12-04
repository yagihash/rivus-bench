package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	defer note(1); defer rt.S(7)
	defer func() {rt.P("fixture.go:8:8 func-lit")
		rt.T(5)
		if rt.D() {
			recover()
		}
	}(); defer rt.S(8)
	if rt.D() {
		panic("boom")
	}
	rt.T(2)
}

func note(n int) {rt.P("fixture.go:20:6 note")
	rt.T(10 + n)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowRecover(a int) (r int) {rt.P("fixture.go:26:6 flowRecover")
	defer func() {rt.P("fixture.go:27:8 func-lit")
		v := recover()
		r = v.(int)
	}(); defer rt.S(27)
	panic(a)
}

func flow_panic_value() {rt.P("fixture.go:34:6 flow_panic_value")
	a := source()
	u := 20
	_ = u
	r := flowRecover(a)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:42:6 ctrl_1")
	a := 10
	u := source()
	_ = u
	r := flowRecover(a)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_panic_value": flow_panic_value,
	"ctrl_1": ctrl_1,
}
