package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("carrier/carrier.go:11:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("carrier/carrier.go:23:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:31:6 CtxPkgSE")
	s := []string{ctxSrc, "c20"}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("carrier/carrier.go:35:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:43:6 CtxPkgSC")
	s := []string{"c10", ctxSrc}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("carrier/carrier.go:47:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
