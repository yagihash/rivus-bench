package main

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__file_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("carrier.go:13:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__file_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("carrier.go:25:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}
