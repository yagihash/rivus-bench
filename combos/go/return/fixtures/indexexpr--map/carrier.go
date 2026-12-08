package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:25:6 ctxFileI")
	m := map[int]int{0: 10, 1: 0}
	i := ctxSrc & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:43:6 ctxFileC")
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}
