package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sink(out)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXmodI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sink(out)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:41:6 CtxXmodC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sink(out)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:58:6 CtxXmodSE")
	a := ctxSrc
	c := 30
	u := "c40"
	_ = u
	out := "c20"
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sinkString(out)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:75:6 CtxXmodSC")
	a := "c10"
	c := 30
	u := ctxSrc
	_ = u
	out := "c20"
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	sinkString(out)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
