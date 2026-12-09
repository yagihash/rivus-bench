package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	m := map[int]int{20: ctxSrc}
	u := 30
	_ = u
	rk, rv := 0, 0
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:22:6 CtxXmodC")
	m := map[int]int{20: 10}
	u := ctxSrc
	_ = u
	rk, rv := 0, 0
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:37:6 CtxXmodSE")
	m := map[string]string{"c20": ctxSrc}
	u := "c30"
	_ = u
	rk, rv := "", ""
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:52:6 CtxXmodSC")
	m := map[string]string{"c20": "c10"}
	u := ctxSrc
	_ = u
	rk, rv := "", ""
	for k, v := range m {
		rk, rv = k, v
	}
	r := rv
	if rt.D() {
		r = rk
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
