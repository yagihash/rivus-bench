package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The recover in tryRecover is not called directly by a deferred function, so it returns
// nil and the panic goes on; only the first deferred function (run last) recovers.
func fixture() {defer rt.P("fixture.go:7:6 fixture")()
	rt.T(1)
	defer func() {defer rt.P("fixture.go:9:8 func-lit")()
		if recover() != nil {
			rt.T(7)
		}
	}(); defer rt.S(9)
	defer func() {defer rt.P("fixture.go:14:8 func-lit")()
		rt.T(5)
		if tryRecover() != nil {
			rt.T(6)
		}
	}(); defer rt.S(14)
	if rt.D() {
		panic("boom")
	}
	rt.T(2)
}

func tryRecover() any {defer rt.P("fixture.go:26:6 tryRecover")()
	return recover()
}
