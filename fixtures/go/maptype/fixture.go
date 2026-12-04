package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func first() {rt.P("fixture.go:5:6 first")
	rt.T(10)
}

func second() {rt.P("fixture.go:9:6 second")
	rt.T(20)
}

// A map type has no behaviour of its own; what it adds is lookup by key: a decision picks
// the key, a missing key gives the zero value with ok false (a nil func is not called).
func fixture() {rt.P("fixture.go:15:6 fixture")
	rt.T(1)
	m := map[string]func(){"a": first, "b": second}
	k := "a"
	if rt.D() {
		k = "b"
	}
	if rt.D() {
		k = "c"
	}
	f, ok := m[k]
	if ok {
		rt.T(2)
		f()
	} else {
		rt.T(3)
	}
	rt.T(9)
}
