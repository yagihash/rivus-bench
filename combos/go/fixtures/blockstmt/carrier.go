package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:21:6 ctxFileC")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	sink(x)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:35:6 ctxFileSE")
	x := ctxSrc
	{
		x := "c20"
		_ = x
	}
	{
		if rt.D() {
			x = "c30"
		}
	}
	sinkString(x)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:49:6 ctxFileSC")
	x := "c10"
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = "c30"
		}
	}
	sinkString(x)
}
