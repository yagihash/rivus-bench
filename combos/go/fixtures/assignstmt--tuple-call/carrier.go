package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__file_pair(p, q)
	_ = b
	sink(a)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:17:6 ctxFileC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__file_pair(p, q)
	_ = b
	sink(a)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:27:6 ctxFileSE")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__file_pair(p, q)
	_ = b
	sinkString(a)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSC")
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__file_pair(p, q)
	_ = b
	sinkString(a)
}
