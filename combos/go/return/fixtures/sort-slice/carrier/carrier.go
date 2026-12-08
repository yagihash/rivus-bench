package carrier

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_slice_moved__pkg_big() int {rt.P("carrier/carrier.go:8:6 flow_slice_moved__pkg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:16:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__pkg_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("carrier/carrier.go:21:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func ctrl_1__pkg_big() int {rt.P("carrier/carrier.go:28:6 ctrl_1__pkg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__pkg_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("carrier/carrier.go:41:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
