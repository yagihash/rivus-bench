package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("carrier/carrier.go:11:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("carrier/carrier.go:23:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
