package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:22:6 ctxFileI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:37:6 ctxFileC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:52:6 ctxFileSE")
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:67:6 ctxFileSC")
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sinkString(r)
}
