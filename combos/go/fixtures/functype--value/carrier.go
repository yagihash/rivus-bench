package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__file_keep
	r := f(x)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__file_keep
	r := f(x)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__file_keep
	r := f(x)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__file_keep
	r := f(x)
	sinkString(r)
}
