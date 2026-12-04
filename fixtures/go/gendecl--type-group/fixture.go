package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// One type declaration with several specs: a defined type, an alias and a type built from them.
type (
	pair  struct{ a, b int }
	alias = pair
	list  []alias
)

func fixture() {rt.P("fixture.go:12:6 fixture")
	rt.T(1)
	l := list{pair{1, 2}}
	if rt.D() {
		l = append(l, alias{3, 4})
	}
	rt.T(10 + len(l))
}
