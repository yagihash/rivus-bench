package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("carrier.go:12:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("carrier.go:23:7 func-lit")
		return n + k
	}(x)
	sink(r)
}
