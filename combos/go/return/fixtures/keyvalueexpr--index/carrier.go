package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:13:6 ctxFileC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return r
}
