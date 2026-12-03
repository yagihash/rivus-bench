package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	defer note(1)
	defer func() {rt.P("fixture.go:8:8 fixture.func1")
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
