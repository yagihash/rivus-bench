package carrier

import (
	"slices"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_sortfunc_moved__xwork_big() int {rt.P("lib/carrier/carrier.go:8:6 flow_sortfunc_moved__xwork_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__xwork_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("lib/carrier/carrier.go:21:21 func-lit")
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

func flow_sortfunc_moved_string__xwork_big() string {rt.P("lib/carrier/carrier.go:34:6 flow_sortfunc_moved_string__xwork_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:42:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__xwork_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("lib/carrier/carrier.go:47:21 func-lit")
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
