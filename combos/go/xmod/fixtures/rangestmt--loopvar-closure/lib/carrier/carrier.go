package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("lib/carrier/carrier.go:11:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodC")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("lib/carrier/carrier.go:23:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodSE")
	s := []string{ctxSrc, "c20"}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("lib/carrier/carrier.go:35:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSC")
	s := []string{"c10", ctxSrc}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("lib/carrier/carrier.go:47:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
