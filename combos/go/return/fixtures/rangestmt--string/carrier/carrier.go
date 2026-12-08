package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowAsStringint(v int) string {rt.P("carrier/carrier.go:7:6 flowAsStringint")
	b := byte(v & 127)
	return string([]byte{b})
}

func flowAsStringstring(v string) string {rt.P("carrier/carrier.go:12:6 flowAsStringstring")
	return v
}

func flowAddRuneint(r int, ch rune) int {rt.P("carrier/carrier.go:16:6 flowAddRuneint")
	return int(ch)
}

func flowAddRunestring(r string, ch rune) string {rt.P("carrier/carrier.go:20:6 flowAddRunestring")
	return r + string(ch)
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:24:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
