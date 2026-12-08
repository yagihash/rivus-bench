package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := 10
	f := func() int {rt.P("carrier.go:9:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	x := ctxSrc
	f := func() int {rt.P("carrier.go:21:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}
