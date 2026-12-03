package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	defer note(1)
	defer func() {rt.P("fixture.go:8:8 fixture.func1")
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
