package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:13:6 CtxPkgC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:19:6 CtxPkgSE")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:25:6 CtxPkgSC")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
