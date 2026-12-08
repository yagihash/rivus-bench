package main

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__file_n{n: x}
	w := flow_unwrap_method__file_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__file_n).n
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__file_n{n: x}
	w := ctrl_1__file_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__file_n).n
	return r
}
