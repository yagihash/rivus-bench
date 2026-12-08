package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("carrier.go:12:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("carrier.go:24:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}
