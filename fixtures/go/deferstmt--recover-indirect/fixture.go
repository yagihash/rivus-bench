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

func flowTry() any {rt.P("fixture.go:32:6 flowTry")
	return recover()
}

func flowIndirect(a int) (r int) {rt.P("fixture.go:36:6 flowIndirect")
	defer func() {rt.P("fixture.go:37:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:41:8 func-lit")
		x := flowTry()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover() {rt.P("fixture.go:48:6 flow_indirect_recover")
	a := source()
	u := 20
	_ = u
	r := flowIndirect(a)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:56:6 ctrl_1")
	a := 10
	u := source()
	_ = u
	r := flowIndirect(a)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_indirect_recover": flow_indirect_recover,
	"ctrl_1": ctrl_1,
}
