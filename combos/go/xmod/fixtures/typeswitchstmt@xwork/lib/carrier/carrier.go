package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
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

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:22:6 CtxXworkSE")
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

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
