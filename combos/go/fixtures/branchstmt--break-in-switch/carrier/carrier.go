package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:29:6 CtxPkgI")
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:51:6 CtxPkgC")
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:73:6 CtxPkgSE")
	a := ctxSrc
	b := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	out := ""
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sinkString(out)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:95:6 CtxPkgSC")
	a := "c10"
	b := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	out := ""
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sinkString(out)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
