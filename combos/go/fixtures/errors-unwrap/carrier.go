package main

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__file_n{n: x}
	w := flow_unwrap_method__file_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__file_n).n
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__file_n{n: x}
	w := ctrl_1__file_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__file_n).n
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:30:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__file_n{n: x}
	w := flow_unwrap_method_string__file_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__file_n).n
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:41:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__file_n{n: x}
	w := ctrl_2__file_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__file_n).n
	sinkString(r)
}
