package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	s := []int{10, ctxSrc}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodC")
	s := []int{ctxSrc, 20}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodSE")
	s := []string{"c10", ctxSrc}
	t := s[1:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodSC")
	s := []string{ctxSrc, "c20"}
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
