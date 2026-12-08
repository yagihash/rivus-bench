package main

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__file_big(), x}
	b := flow_sort_moved__file_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__file_big(), x}
	b := ctrl_1__file_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:30:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__file_big(), x}
	b := flow_sort_moved_string__file_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:41:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__file_big(), x}
	b := ctrl_2__file_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}
