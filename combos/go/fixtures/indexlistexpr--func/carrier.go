package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("carrier.go:11:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("carrier.go:22:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("carrier.go:33:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("carrier.go:44:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}
