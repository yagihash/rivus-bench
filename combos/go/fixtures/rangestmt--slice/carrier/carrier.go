package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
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

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:20:6 CtxPkgC")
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

func sink(v int) { rt.Sink(v) }
