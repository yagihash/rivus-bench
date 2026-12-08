package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := [2]int{ctxSrc, 20}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	a := [2]int{10, ctxSrc}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	a := [2]string{ctxSrc, "c20"}
	t := a[:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	a := [2]string{"c10", ctxSrc}
	t := a[:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sinkString(r)
}
