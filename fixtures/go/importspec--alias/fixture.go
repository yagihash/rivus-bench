package main

import (
	str "strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// An alias replaces the package's name in the file.
func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
	s := str.Repeat("a", 2)
	if rt.D() {
		s = str.ToUpper(s)
	}
	rt.T(10 + len(s))
}
