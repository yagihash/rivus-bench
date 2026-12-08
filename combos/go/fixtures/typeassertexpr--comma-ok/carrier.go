package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:22:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(string)
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:52:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(string)
	if !ok {
		v = "mark"
	}
	sinkString(v)
}
