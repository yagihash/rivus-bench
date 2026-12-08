package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__file_indirect(a)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:15:6 ctxFileC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__file_indirect(a)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:23:6 ctxFileSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__file_indirect(a)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__file_indirect(a)
	sinkString(r)
}
