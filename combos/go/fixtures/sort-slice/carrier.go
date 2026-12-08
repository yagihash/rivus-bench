package main

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__file_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("carrier.go:13:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__file_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("carrier.go:25:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:32:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string__file_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("carrier.go:37:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:44:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__file_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("carrier.go:49:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}
