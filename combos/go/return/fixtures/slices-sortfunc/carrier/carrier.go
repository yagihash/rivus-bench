package carrier

import (
	"slices"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_sortfunc_moved__pkg_big() int {rt.P("carrier/carrier.go:8:6 flow_sortfunc_moved__pkg_big")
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
	s := []int{flow_sortfunc_moved__pkg_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("carrier/carrier.go:21:21 func-lit")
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

func ctrl_1__pkg_big() int {rt.P("carrier/carrier.go:34:6 ctrl_1__pkg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:42:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__pkg_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("carrier/carrier.go:47:21 func-lit")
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

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
