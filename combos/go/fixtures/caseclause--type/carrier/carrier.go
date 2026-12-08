package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:26:6 CtxPkgI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:45:6 CtxPkgC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:64:6 CtxPkgSE")
	x := ctxSrc
	c := 30
	u := "c40"
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := ""
	switch v := i.(type) {
	case string:
		r = v
	case float64:
		r = "c20"
	}
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:83:6 CtxPkgSC")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := ""
	switch v := i.(type) {
	case string:
		r = v
	case float64:
		r = "c20"
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
