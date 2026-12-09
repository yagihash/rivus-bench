package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXmodC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:27:6 CtxXmodSE")
	s := []string{"c10", ctxSrc}
	t := s[0:1:1]
	c := "c30"
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:37:6 CtxXmodSC")
	s := []string{"c10", "c20"}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
