package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXmodC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodSE")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodSC")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
