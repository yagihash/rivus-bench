package carrier

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgI(ctxSrc int) int {rt.P("carrier/carrier.go:8:6 CtxPkgI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("carrier/carrier.go:13:22 func-lit")
		return j >= k
	})
	return i
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("carrier/carrier.go:24:22 func-lit")
		return j >= k
	})
	return i
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
