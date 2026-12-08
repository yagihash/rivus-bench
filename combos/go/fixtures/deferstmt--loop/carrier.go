package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__file_loop(&x, [2]int{a, b})
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:15:6 ctxFileC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__file_loop(&x, [2]int{a, b})
	sink(x)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:23:6 ctxFileSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__file_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSC")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__file_loop(&x, [2]string{a, b})
	sinkString(x)
}
