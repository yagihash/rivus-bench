package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	c := flowVal_flow_receiver_copy__file{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	c := flowVal_ctrl_1__file{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	c := flowVal_flow_receiver_copy_string__file{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	c := flowVal_ctrl_2__file{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}
