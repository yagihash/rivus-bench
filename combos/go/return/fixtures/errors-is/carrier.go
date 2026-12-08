package main

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:8:6 ctxFileI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__file_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:22:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__file_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}
