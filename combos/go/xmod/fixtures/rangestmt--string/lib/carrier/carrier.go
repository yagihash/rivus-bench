package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowAsStringint(v int) string {rt.P("lib/carrier/carrier.go:7:6 flowAsStringint")
	b := byte(v & 127)
	return string([]byte{b})
}

func flowAsStringstring(v string) string {rt.P("lib/carrier/carrier.go:12:6 flowAsStringstring")
	return v
}

func flowAddRuneint(r int, ch rune) int {rt.P("lib/carrier/carrier.go:16:6 flowAddRuneint")
	return int(ch)
}

func flowAddRunestring(r string, ch rune) string {rt.P("lib/carrier/carrier.go:20:6 flowAddRunestring")
	return r + string(ch)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:36:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:48:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:60:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
