package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := 20
	set := func(n int) {rt.P("carrier.go:9:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	return x
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	x := 20
	set := func(n int) {rt.P("carrier.go:21:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	return x
}
