package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__file(a)
	r := c()
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__file(a)
	r := c()
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__file(a)
	r := c()
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__file(a)
	r := c()
	sinkString(r)
}
