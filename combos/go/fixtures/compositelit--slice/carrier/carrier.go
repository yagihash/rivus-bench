package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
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

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:23:6 CtxPkgC")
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

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:39:6 CtxPkgSE")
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

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:55:6 CtxPkgSC")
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
