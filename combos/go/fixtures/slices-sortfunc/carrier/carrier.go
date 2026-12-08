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

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:16:6 CtxPkgE")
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
	sink(r)
}

func ctrl_1__pkg_big() int {rt.P("carrier/carrier.go:34:6 ctrl_1__pkg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:42:6 CtxPkgC")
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
	sink(r)
}

func flow_sortfunc_moved_string__pkg_big() string {rt.P("carrier/carrier.go:60:6 flow_sortfunc_moved_string__pkg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:68:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__pkg_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("carrier/carrier.go:73:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__pkg_big() string {rt.P("carrier/carrier.go:86:6 ctrl_2__pkg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:94:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__pkg_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("carrier/carrier.go:99:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
