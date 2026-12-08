package main

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:8:6 ctxFileI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("carrier.go:13:22 func-lit")
		return j >= k
	})
	return i
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("carrier.go:24:22 func-lit")
		return j >= k
	})
	return i
}
