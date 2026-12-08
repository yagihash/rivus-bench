package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	k := ctxSrc
	f := func(n int) int {rt.P("carrier.go:9:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	k := 10
	f := func(n int) int {rt.P("carrier.go:21:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSE")
	k := ctxSrc
	f := func(n string) string {rt.P("carrier.go:33:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSC")
	k := "c10"
	f := func(n string) string {rt.P("carrier.go:45:7 func-lit")
		return n + k
	}
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(n)
	sinkString(r)
}
