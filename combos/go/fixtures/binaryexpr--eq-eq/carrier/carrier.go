package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowKeyint(v int) int {rt.P("carrier/carrier.go:7:6 flowKeyint")
	return v & 1
}

func flowKeystring(v string) string {rt.P("carrier/carrier.go:11:6 flowKeystring")
	n := len(v) - 1
	return v[n:]
}

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:16:6 CtxPkgI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:30:6 CtxPkgC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func CtxPkgSI(ctxSrc string) {rt.P("carrier/carrier.go:44:6 CtxPkgSI")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:58:6 CtxPkgSC")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
