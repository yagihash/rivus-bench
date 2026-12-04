package main

import (
	"math"
	"strconv"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
	// strconv.Itoa and math.MaxInt8 are qualified by the package name: the callee is not
	// a function of the fixture, so no call edge is recorded.
	n := 1
	if rt.D() {
		n = math.MaxInt8
	}
	s := strconv.Itoa(n)
	rt.T(10 + len(s))
	rt.T(9)
}
