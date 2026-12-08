package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:22:6 ctxFileI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:37:6 ctxFileC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:52:6 ctxFileSE")
	a := ctxSrc
	c := 30
	u := "c40"
	_ = u
	out := "c20"
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sinkString(out)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:67:6 ctxFileSC")
	a := "c10"
	c := 30
	u := ctxSrc
	_ = u
	out := "c20"
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sinkString(out)
}
