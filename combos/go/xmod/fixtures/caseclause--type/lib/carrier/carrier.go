package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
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

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:26:6 CtxXmodI")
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

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:45:6 CtxXmodC")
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

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:64:6 CtxXmodSE")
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

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:83:6 CtxXmodSC")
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
