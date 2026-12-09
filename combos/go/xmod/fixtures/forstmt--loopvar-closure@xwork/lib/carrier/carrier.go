package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("lib/carrier/carrier.go:10:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkSE")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("lib/carrier/carrier.go:21:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
