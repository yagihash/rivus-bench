package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:14:6 ctxFileC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:21:6 ctxFileSE")
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:28:6 ctxFileSC")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}
