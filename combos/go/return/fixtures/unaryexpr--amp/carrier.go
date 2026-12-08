package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:15:6 ctxFileC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	return r
}
