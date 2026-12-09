package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	a := ctxSrc
	m := 20
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:26:6 CtxXmodI")
	a := 10
	m := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:45:6 CtxXmodC")
	a := 10
	m := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:64:6 CtxXmodSE")
	a := ctxSrc
	m := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:83:6 CtxXmodSC")
	a := "c10"
	m := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
