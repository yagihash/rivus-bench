package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:19:6 CtxXworkSE")
	s := []string{ctxSrc, "mark"}
	i := 20 & 1
	u := "c30"
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
