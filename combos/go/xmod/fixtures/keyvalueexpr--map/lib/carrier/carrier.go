package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	i := 20 & 1
	m := map[int]int{0: -5, 1: ctxSrc}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodI")
	i := ctxSrc & 1
	m := map[int]int{0: -5, 1: 10}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodC")
	i := 20 & 1
	m := map[int]int{0: -5, 1: 10}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSE")
	i := 20 & 1
	m := map[int]string{0: "mark", 1: ctxSrc}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:55:6 CtxXmodSC")
	i := 20 & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
