package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("carrier/carrier.go:10:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("carrier/carrier.go:21:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:29:6 CtxPkgSE")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("carrier/carrier.go:32:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:40:6 CtxPkgSC")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("carrier/carrier.go:43:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
