package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	return m[0]
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:15:6 ctxFileC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	return m[0]
}
