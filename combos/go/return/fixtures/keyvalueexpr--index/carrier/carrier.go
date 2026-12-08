package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:13:6 CtxPkgC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
