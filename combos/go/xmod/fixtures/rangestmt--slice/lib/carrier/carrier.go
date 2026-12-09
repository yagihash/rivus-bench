package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:20:6 CtxXmodC")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:33:6 CtxXmodSE")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:46:6 CtxXmodSC")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
