package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The panic in the body unwinds through yield and the iterator's defer; the defer in
// the body belongs to fixture and runs when it exits.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	defer func() {rt.P("fixture.go:9:8 fixture.func1")
		rt.T(6)
		if rt.D() {
			recover()
		}
	}()
	for v := range numbers {rt.P("fixture.go:15:2 fixture.range1")
		rt.T(10 + v)
		defer note(v)
		if rt.D() {
			panic("boom")
		}
		rt.T(4)
	}
	rt.T(9)
}

func note(n int) {rt.P("fixture.go:26:6 note")
	rt.T(30 + n)
}

func numbers(yield func(int) bool) {rt.P("fixture.go:30:6 numbers")
	rt.T(20)
	defer func() {rt.P("fixture.go:32:8 numbers.func1")
		rt.T(25)
	}()
	for i := 1; i <= 2; i++ {
		rt.T(21)
		if !yield(i) {
			rt.T(22)
			return
		}
		rt.T(23)
	}
	rt.T(24)
}
