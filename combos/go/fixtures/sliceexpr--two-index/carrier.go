package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	s := []int{10, ctxSrc}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	s := []int{ctxSrc, 20}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	s := []string{"c10", ctxSrc}
	t := s[1:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	s := []string{ctxSrc, "c20"}
	t := s[1:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	sinkString(r)
}
