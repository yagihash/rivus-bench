package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func CtxPkgI(ctxSrc int) int {rt.P("carrier/carrier.go:19:6 CtxPkgI")
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
