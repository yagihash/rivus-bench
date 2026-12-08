package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:24:6 ctxFileI")
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:41:6 ctxFileC")
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:58:6 ctxFileSE")
	a := ctxSrc
	b := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:75:6 ctxFileSC")
	a := "c10"
	b := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sinkString(r)
}
