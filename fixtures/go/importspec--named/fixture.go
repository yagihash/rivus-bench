package main

import (
	"github.com/yagihash/rivus-bench/fixtures/go/importspec--named/dep"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// The imported package is initialized before the fixture's own package: dep.Ready is
// already true when the fixture runs.
func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	if dep.Ready && rt.D() {
		rt.T(2)
	}
	rt.T(3)
}

