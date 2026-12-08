package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__file_loop(&x, [2]int{a, b})
	return x
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:15:6 ctxFileC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__file_loop(&x, [2]int{a, b})
	return x
}
