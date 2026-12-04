package main

import (
	_ "unicode"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// A blank import only initializes the package, and imports no name.
func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
	if rt.D() {
		rt.T(2)
	}
}
