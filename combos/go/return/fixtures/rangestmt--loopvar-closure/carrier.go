package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("carrier.go:11:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("carrier.go:23:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}
