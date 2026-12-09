package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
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

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:20:6 CtxXworkSE")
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

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
