package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := [2]int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:20:6 CtxPkgC")
	a := [2]int{10, 20}
	c := ctxSrc
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:33:6 CtxPkgSE")
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:46:6 CtxPkgSC")
	a := [2]string{"c10", "c20"}
	c := ctxSrc
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
