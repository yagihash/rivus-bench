package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {defer rt.P("fixture.go:5:6 fixture")()
	rt.T(1)
	defer note(1); defer rt.S(7)
	defer func() {defer rt.P("fixture.go:8:8 func-lit")()
		rt.T(5)
	}(); defer rt.S(8)
	if rt.D() {
		defer other(); defer rt.S(12)
	}
	rt.T(2)
	if rt.D() {
		rt.T(3)
		return
	}
	rt.T(4)
}

func note(n int) {defer rt.P("fixture.go:22:6 note")()
	rt.T(10 + n)
}

func other() {defer rt.P("fixture.go:26:6 other")()
	rt.T(20)
}
