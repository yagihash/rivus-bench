package main

import (
	"runtime"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// runtime.Goexit runs the deferred calls of the callee and of the callers up to the start
// of the goroutine, then ends it. recover returns nil during it, so the panic path is not
// taken.
func fixture() {rt.P("fixture.go:12:6 fixture")
	rt.T(1)
	defer func() {rt.P("fixture.go:14:8 func-lit")
		rt.T(7)
		if recover() != nil {
			rt.T(8)
		}
	}(); defer rt.S(14)
	callee()
	rt.T(2)
}

func callee() {rt.P("fixture.go:24:6 callee")
	rt.T(3)
	defer note(1); defer rt.S(26)
	defer func() {rt.P("fixture.go:27:8 func-lit")
		rt.T(5)
		if recover() != nil {
			rt.T(6)
		}
	}(); defer rt.S(27)
	if rt.D() {
		rt.T(4)
		runtime.Goexit()
	}
	rt.T(9)
}

func note(n int) {rt.P("fixture.go:40:6 note")
	rt.T(10 + n)
}
