package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := 10
	f := func() int {rt.P("carrier.go:9:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	x := ctxSrc
	f := func() int {rt.P("carrier.go:21:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSE")
	x := "c10"
	f := func() string {rt.P("carrier.go:33:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSC")
	x := ctxSrc
	f := func() string {rt.P("carrier.go:45:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}
