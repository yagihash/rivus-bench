package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A label at the end of a block labels an empty statement the parser adds itself.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	if rt.D() {
		goto end
	}
	rt.T(2)
end:
}
