package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileI(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x >= y {
		r = 1
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:21:6 ctxFileC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x >= y {
		r = 1
	}
	sink(r)
}

func ctxFileSI(ctxSrc string) {rt.P("carrier.go:35:6 ctxFileSI")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x >= y {
		r = 1
	}
	sink(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:49:6 ctxFileSC")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x >= y {
		r = 1
	}
	sink(r)
}
