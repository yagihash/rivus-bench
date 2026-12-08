package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := 20
	set := func(n int) {rt.P("carrier.go:9:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	x := 20
	set := func(n int) {rt.P("carrier.go:21:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSE")
	x := "c20"
	set := func(n string) {rt.P("carrier.go:33:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSC")
	x := "c20"
	set := func(n string) {rt.P("carrier.go:45:9 func-lit")
		x = n
	}
	n := "c10"
	u := ctxSrc
	_ = u
	set(n)
	sinkString(x)
}
