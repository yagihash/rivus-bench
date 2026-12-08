package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:14:6 ctxFileC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	return r
}
