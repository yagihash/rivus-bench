package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__file_work(&x, a)
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__file_work(&x, a)
	sink(x)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__file_work(&x, a)
	sinkString(x)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__file_work(&x, a)
	sinkString(x)
}
