package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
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
	return r
}

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:26:6 ctxFileI")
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
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:45:6 ctxFileC")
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
	return r
}
