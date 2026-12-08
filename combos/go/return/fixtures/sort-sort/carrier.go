package main

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__file_big(), x}
	b := flow_sort_moved__file_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__file_big(), x}
	b := ctrl_1__file_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}
