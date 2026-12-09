package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:22:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:37:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:52:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
