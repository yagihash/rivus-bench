package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	m := map[int]int{0: ctxSrc}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func CtxPkgI(ctxSrc int) int {rt.P("carrier/carrier.go:19:6 CtxPkgI")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
