package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The recover in tryRecover is not called directly by a deferred function, so it returns
// nil and the panic goes on; only the first deferred function (run last) recovers.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	defer func() {rt.P("fixture.go:9:8 func-lit")
		if recover() != nil {
			rt.T(7)
		}
	}()
	defer func() {rt.P("fixture.go:14:8 func-lit")
		rt.T(5)
		if tryRecover() != nil {
			rt.T(6)
		}
	}()
	if rt.D() {
		panic("boom")
	}
	rt.T(2)
}

func tryRecover() any {rt.P("fixture.go:26:6 tryRecover")
	return recover()
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indirect_recover_try() any {rt.P("fixture.go:32:6 flow_indirect_recover_try")
	return recover()
}

func flow_indirect_recover_indirect(a int) (r int) {rt.P("fixture.go:36:6 flow_indirect_recover_indirect")
	defer func() {rt.P("fixture.go:37:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:41:8 func-lit")
		x := flow_indirect_recover_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover() {rt.P("fixture.go:48:6 flow_indirect_recover")
	a := source()
	u := 20
	_ = u
	r := flow_indirect_recover_indirect(a)
	sink(r)
}

func flow_indirect_recover_string_try() any {rt.P("fixture.go:56:6 flow_indirect_recover_string_try")
	return recover()
}

func flow_indirect_recover_string_indirect(a string) (r string) {rt.P("fixture.go:60:6 flow_indirect_recover_string_indirect")
	defer func() {rt.P("fixture.go:61:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:65:8 func-lit")
		x := flow_indirect_recover_string_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover_string() {rt.P("fixture.go:72:6 flow_indirect_recover_string")
	a := sourceString()
	u := "c20"
	_ = u
	r := flow_indirect_recover_string_indirect(a)
	sinkString(r)
}

func ctrl_1_try() any {rt.P("fixture.go:80:6 ctrl_1_try")
	return recover()
}

func ctrl_1_indirect(a int) (r int) {rt.P("fixture.go:84:6 ctrl_1_indirect")
	defer func() {rt.P("fixture.go:85:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:89:8 func-lit")
		x := ctrl_1_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1() {rt.P("fixture.go:96:6 ctrl_1")
	a := 10
	u := source()
	_ = u
	r := ctrl_1_indirect(a)
	sink(r)
}

func ctrl_2_try() any {rt.P("fixture.go:104:6 ctrl_2_try")
	return recover()
}

func ctrl_2_indirect(a string) (r string) {rt.P("fixture.go:108:6 ctrl_2_indirect")
	defer func() {rt.P("fixture.go:109:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:113:8 func-lit")
		x := ctrl_2_try()
		_ = x
	}()
	panic(a)
}

func ctrl_2() {rt.P("fixture.go:120:6 ctrl_2")
	a := "c10"
	u := sourceString()
	_ = u
	r := ctrl_2_indirect(a)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_indirect_recover": flow_indirect_recover,
	"flow_indirect_recover_string": flow_indirect_recover_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
