package main

import (
	. "strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// A dot import brings the exported names into the file's scope, without a qualifier.
func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
	s := Repeat("a", 2)
	if rt.D() {
		s = ToUpper(s)
	}
	rt.T(10 + len(s))
}
