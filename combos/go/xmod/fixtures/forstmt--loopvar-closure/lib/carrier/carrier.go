package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("lib/carrier/carrier.go:10:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("lib/carrier/carrier.go:21:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodSE")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("lib/carrier/carrier.go:32:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodSC")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("lib/carrier/carrier.go:43:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
