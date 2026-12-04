package main

import (
	_ "github.com/yagihash/rivus-bench/fixtures/go/importspec--side-effect/dep"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// The init function of an imported package runs once, before main, although nothing in
// the source calls it: the import is the cause. The package makes no mark: it is not the fixture's file.
func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	if rt.D() {
		rt.T(2)
	}
}

