package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The initialization follows the dependencies, not the order of the source: x calls f,
// which reads y, so y is initialized first and g runs before f.
var x = f()
var y = g()

func f() int {rt.P("fixture.go:10:6 f")
	rt.T(2)
	return y + 1
}

func g() int {rt.P("fixture.go:15:6 g")
	rt.T(1)
	return 1
}

func fixture() {rt.P("fixture.go:20:6 fixture")
	rt.T(3)
	if rt.D() {
		rt.T(10 + x)
	}
	rt.T(9)
}
