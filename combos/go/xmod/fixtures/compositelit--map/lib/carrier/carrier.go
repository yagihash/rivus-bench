package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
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

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:23:6 CtxXmodC")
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

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:39:6 CtxXmodSE")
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

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:55:6 CtxXmodSC")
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
