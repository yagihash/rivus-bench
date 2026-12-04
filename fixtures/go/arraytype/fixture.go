package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func first() {rt.P("fixture.go:5:6 first")
	rt.T(10)
}

func second() {rt.P("fixture.go:9:6 second")
	rt.T(20)
}

// An array type has no behaviour of its own; what it adds is value semantics: g := fs
// copies the array, so storing second into g[0] leaves fs[0] as first. An element is
// picked by a decision and called through the index.
func fixture() {rt.P("fixture.go:16:6 fixture")
	rt.T(1)
	fs := [2]func(){first, second}
	g := fs
	g[0] = second
	i := 0
	if rt.D() {
		i = 1
	}
	rt.T(2)
	fs[i]()
	g[0]()
	rt.T(9)
}
