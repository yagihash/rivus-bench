package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("carrier/carrier.go:10:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("carrier/carrier.go:21:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
