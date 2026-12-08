package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	f := flowPickflow_value_first__file
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:17:6 ctxFileC")
	f := flowPickctrl_1__file
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:27:6 ctxFileSE")
	f := flowPickflow_value_first_string__file
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSC")
	f := flowPickctrl_2__file
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}
