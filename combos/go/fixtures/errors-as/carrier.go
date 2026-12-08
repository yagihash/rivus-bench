package main

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__file_n{n: x}
	w := flow_as_chain__file_w{inner: inner}
	var target flow_as_chain__file_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:21:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__file_n{n: x}
	w := ctrl_1__file_w{inner: inner}
	var target ctrl_1__file_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__file_n{n: x}
	w := flow_as_chain_string__file_w{inner: inner}
	var target flow_as_chain_string__file_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:47:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__file_n{n: x}
	w := ctrl_2__file_w{inner: inner}
	var target ctrl_2__file_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}
