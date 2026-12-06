package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	defer note(1)
	defer func() {rt.P("fixture.go:8:8 func-lit")
		rt.T(5)
		if rt.D() {
			recover()
		}
	}()
	if rt.D() {
		panic("boom")
	}
	rt.T(2)
}

func note(n int) {rt.P("fixture.go:20:6 note")
	rt.T(10 + n)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value_recover(a int) (r int) {rt.P("fixture.go:26:6 flow_panic_value_recover")
	defer func() {rt.P("fixture.go:27:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value() {rt.P("fixture.go:34:6 flow_panic_value")
	a := source()
	u := 20
	_ = u
	r := flow_panic_value_recover(a)
	sink(r)
}

func flow_panic_value_string_recover(a string) (r string) {rt.P("fixture.go:42:6 flow_panic_value_string_recover")
	defer func() {rt.P("fixture.go:43:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func flow_panic_value_string() {rt.P("fixture.go:50:6 flow_panic_value_string")
	a := sourceString()
	u := "c20"
	_ = u
	r := flow_panic_value_string_recover(a)
	sinkString(r)
}

func ctrl_1_recover(a int) (r int) {rt.P("fixture.go:58:6 ctrl_1_recover")
	defer func() {rt.P("fixture.go:59:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1() {rt.P("fixture.go:66:6 ctrl_1")
	a := 10
	u := source()
	_ = u
	r := ctrl_1_recover(a)
	sink(r)
}

func ctrl_2_recover(a string) (r string) {rt.P("fixture.go:74:6 ctrl_2_recover")
	defer func() {rt.P("fixture.go:75:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctrl_2() {rt.P("fixture.go:82:6 ctrl_2")
	a := "c10"
	u := sourceString()
	_ = u
	r := ctrl_2_recover(a)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_panic_value": flow_panic_value,
	"flow_panic_value_string": flow_panic_value_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
