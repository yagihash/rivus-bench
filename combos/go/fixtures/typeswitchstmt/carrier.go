package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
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

func ctxFileC(ctxSrc int) {rt.P("carrier.go:22:6 ctxFileC")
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

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSE")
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

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:52:6 ctxFileSC")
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
