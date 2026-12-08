package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	m := map[int]int{0: ctxSrc}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileI")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:31:6 ctxFileC")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSE")
	m := map[int]string{0: ctxSrc}
	k := 20 & 1
	u := "c30"
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:55:6 ctxFileSC")
	m := map[int]string{0: "c10"}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}
