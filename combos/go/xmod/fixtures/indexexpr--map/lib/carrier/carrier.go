package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodI")
	m := map[int]int{0: 10, 1: 0}
	i := ctxSrc & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodC")
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:61:6 CtxXmodSE")
	m := map[int]string{0: ctxSrc, 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := "c40"
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:79:6 CtxXmodSC")
	m := map[int]string{0: "c10", 1: ""}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = "mark"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
