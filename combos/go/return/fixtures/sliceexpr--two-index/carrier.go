package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	s := []int{10, ctxSrc}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:18:6 ctxFileC")
	s := []int{ctxSrc, 20}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	return r
}
