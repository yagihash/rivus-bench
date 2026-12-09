package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowKeyint(v int) int {rt.P("lib/carrier/carrier.go:7:6 flowKeyint")
	return v & 1
}

func flowKeystring(v string) string {rt.P("lib/carrier/carrier.go:11:6 flowKeystring")
	n := len(v) - 1
	return v[n:]
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXmodI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:30:6 CtxXmodC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func CtxXmodSI(ctxSrc string) {rt.P("lib/carrier/carrier.go:44:6 CtxXmodSI")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:58:6 CtxXmodSC")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
