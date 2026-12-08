package main

import (
	"slices"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__file_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("carrier.go:13:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:26:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__file_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("carrier.go:31:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}
