package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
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

func ctxFileC(ctxSrc int) {rt.P("carrier.go:23:6 ctxFileC")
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

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:39:6 ctxFileSE")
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

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:55:6 ctxFileSC")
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
