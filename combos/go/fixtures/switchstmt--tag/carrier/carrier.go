package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = 20
	}
	sink(r)
}

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:24:6 CtxPkgI")
	t := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:41:6 CtxPkgC")
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func sink(v int) { rt.Sink(v) }
