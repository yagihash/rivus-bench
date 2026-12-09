package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	s := []int{ctxSrc, 20}
	t := s
	c := 30
	u := 40
	_ = u
	if rt.D() {
		t[0] = c
	}
	r := s[0]
	if rt.D() {
		r = s[1]
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:23:6 CtxXmodC")
	s := []int{10, 20}
	t := s
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		t[0] = c
	}
	r := s[0]
	if rt.D() {
		r = s[1]
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:39:6 CtxXmodSE")
	s := []string{ctxSrc, "c20"}
	t := s
	c := "c30"
	u := "c40"
	_ = u
	if rt.D() {
		t[0] = c
	}
	r := s[0]
	if rt.D() {
		r = s[1]
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:55:6 CtxXmodSC")
	s := []string{"c10", "c20"}
	t := s
	c := "c30"
	u := ctxSrc
	_ = u
	if rt.D() {
		t[0] = c
	}
	r := s[0]
	if rt.D() {
		r = s[1]
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
