package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go func() {rt.P("carrier.go:12:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go func() {rt.P("carrier.go:24:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSE")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go func() {rt.P("carrier.go:36:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSC")
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go func() {rt.P("carrier.go:48:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
}
