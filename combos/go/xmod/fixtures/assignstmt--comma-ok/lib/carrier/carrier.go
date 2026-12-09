package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	m := map[int]int{0: ctxSrc}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodI")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodC")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSE")
	m := map[int]string{0: ctxSrc}
	k := 20 & 1
	u := "c30"
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:55:6 CtxXmodSC")
	m := map[int]string{0: "c10"}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
