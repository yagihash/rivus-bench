package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// One call is deferred per iteration with that iteration's i; they run in reverse order
// at the function exit, after rt.T(9).
func fixture() {defer rt.P("fixture.go:7:6 fixture")()
	rt.T(1)
	for i := 0; i < 3; i++ {
		rt.T(2)
		defer note(i); defer rt.S(11)
		if rt.D() {
			break
		}
	}
	rt.T(9)
}

func note(n int) {defer rt.P("fixture.go:19:6 note")()
	rt.T(10 + n)
}
