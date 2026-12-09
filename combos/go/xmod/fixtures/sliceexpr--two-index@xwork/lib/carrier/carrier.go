package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	s := []int{10, ctxSrc}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkSE")
	s := []string{"c10", ctxSrc}
	t := s[1:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
