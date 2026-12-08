package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func CtxPkgI(ctxSrc int) int {rt.P("carrier/carrier.go:22:6 CtxPkgI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:37:6 CtxPkgC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
