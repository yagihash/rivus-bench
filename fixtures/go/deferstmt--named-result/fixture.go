package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// return 3 sets n to 3, then the deferred closure doubles it: the caller sees 6, or 8
// after the return 4 path. The mark 10+r shows the value the caller got.
func fixture() {defer rt.P("fixture.go:7:6 fixture")()
	r := result()
	rt.T(10 + r)
}

func result() (n int) {defer rt.P("fixture.go:12:6 result")()
	rt.T(1)
	defer func() {defer rt.P("fixture.go:14:8 func-lit")()
		n *= 2
		rt.T(5)
	}(); defer rt.S(14)
	n = 1
	if rt.D() {
		rt.T(2)
		return 3
	}
	rt.T(3)
	return 4
}
