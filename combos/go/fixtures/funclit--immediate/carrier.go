package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("carrier.go:12:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("carrier.go:23:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	x := ctxSrc
	k := "c20"
	u := "c30"
	_ = u
	r := func(n string) string {rt.P("carrier.go:34:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	x := "c10"
	k := "c20"
	u := ctxSrc
	_ = u
	r := func(n string) string {rt.P("carrier.go:45:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}
