package main

import (
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// An import makes the package's exported names available under its name; the standard
// library is not part of the fixture, so the call of strings.Repeat is not an edge.
func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	s := strings.Repeat("a", 2)
	if rt.D() {
		s = strings.ToUpper(s)
	}
	rt.T(10 + len(s))
}
