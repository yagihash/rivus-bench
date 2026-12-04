package main

import (
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	up := func(r rune) rune {rt.P("fixture.go:11:8 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return r + 1
		}
		rt.T(12)
		return r
	}
	s := strings.Map(up, "ab")
	rt.T(2)
	_ = s
}
