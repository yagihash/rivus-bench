package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	m := map[int]int{0: ctxSrc, 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:23:6 ctxFileC")
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:39:6 ctxFileSE")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	n := m
	c := "c30"
	u := "c40"
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:55:6 ctxFileSC")
	m := map[int]string{0: "c10", 1: "c20"}
	n := m
	c := "c30"
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sinkString(r)
}
