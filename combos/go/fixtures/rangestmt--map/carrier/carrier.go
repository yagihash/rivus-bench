package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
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

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:22:6 CtxPkgC")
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

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:37:6 CtxPkgSE")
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

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:52:6 CtxPkgSC")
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
