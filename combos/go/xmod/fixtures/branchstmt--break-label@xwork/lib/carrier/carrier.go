package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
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

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:26:6 CtxXworkSE")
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

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
