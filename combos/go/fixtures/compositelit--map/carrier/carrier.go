package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	m := map[int]int{0: ctxSrc, 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:23:6 CtxPkgC")
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:39:6 CtxPkgSE")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	n := m
	c := "c30"
	u := "c40"
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:55:6 CtxPkgSC")
	m := map[int]string{0: "c10", 1: "c20"}
	n := m
	c := "c30"
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
