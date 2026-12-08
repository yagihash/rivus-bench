package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__file(x)
	y := int(r)
	sink(y)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__file(x)
	y := int(r)
	sink(y)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__file(x)
	y := string(r)
	sinkString(y)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__file(x)
	y := string(r)
	sinkString(y)
}
